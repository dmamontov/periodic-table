package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/dmamontov/periodic-table/apps/backend/internal/cli/deps"
	"github.com/dmamontov/periodic-table/apps/backend/internal/transformers/catalogdata"
	"github.com/dmamontov/periodic-table/apps/backend/internal/usecases/catalog"
	"github.com/spf13/cobra"
)

type ownerForm func(...*huh.Group) error

func newCollectionCommand() *cobra.Command {
	return newOwnerCommand("collection", "Add or edit a sample in the collection", collectionForm)
}

func newWishlistCommand() *cobra.Command {
	return newOwnerCommand("wishlist", "Add or edit a wishlist candidate", wishlistForm)
}

func newOwnerCommand(
	name, help string, change func(ownerForm, *catalog.Edit, string) error,
) *cobra.Command {
	cmd := &cobra.Command{Use: name + " [SYMBOL]", Short: help, Args: cobra.MaximumNArgs(1)}
	accessible := cmd.Flags().Bool("accessible", false, "use text prompts without terminal animations")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		input := cmd.InOrStdin()
		if *accessible {
			input = promptReader{bufio.NewReader(input)}
		}

		run := func(groups ...*huh.Group) error {
			return huh.NewForm(groups...).
				WithTheme(huh.ThemeCatppuccin()).
				WithAccessible(*accessible).
				WithInput(input).
				WithOutput(cmd.OutOrStdout()).
				RunWithContext(cmd.Context())
		}

		err := withStore(cmd.Context(), func(stores deps.Stores) error {
			return editCatalog(cmd.Context(), stores.CatalogUseCase, run, args, name, change, cmd)
		})
		if errors.Is(err, huh.ErrUserAborted) {
			return nil
		}

		return err
	}

	return cmd
}

// Huh opens a new scanner for each accessible field. Keep the text for later fields in the shared reader.
type promptReader struct{ *bufio.Reader }

func (r promptReader) Read(data []byte) (int, error) {
	return r.Reader.Read(data[:min(len(data), 1)])
}

func editCatalog(
	ctx context.Context, service *catalog.UseCase, run ownerForm, args []string, name string,
	change func(ownerForm, *catalog.Edit, string) error, cmd *cobra.Command,
) error {
	input, err := service.OpenEdit(ctx)
	if err != nil {
		return err
	}

	symbol, err := chooseElement(run, input.Document.Elements, args)
	if err != nil {
		return err
	}

	if err := change(run, input, symbol); err != nil {
		return err
	}

	var save bool

	confirm := huh.NewConfirm().Title("Save " + symbol + " in " + name + "?").
		Description("The website will use a new catalog version as soon as this saves.").
		Affirmative("Save to PostgreSQL").Negative("Cancel").Value(&save)
	if err := run(huh.NewGroup(confirm)); err != nil || !save {
		return err
	}

	version, err := service.SaveEdit(ctx, input)
	if err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Saved %s · catalog %s\n", symbol, version[:12])

	return nil
}

func chooseElement(run ownerForm, elements []catalogdata.Element, args []string) (string, error) {
	if len(args) > 0 {
		for _, element := range elements {
			if strings.EqualFold(element.Symbol, args[0]) {
				return element.Symbol, nil
			}
		}

		return "", fmt.Errorf("unknown element %q", args[0])
	}

	options := make([]huh.Option[string], 0, len(elements))
	for _, element := range elements {
		label := fmt.Sprintf("%3d  %s · %s", element.Number, element.Symbol, element.Name["en"])
		options = append(options, huh.NewOption(label, element.Symbol))
	}

	var symbol string

	field := huh.NewSelect[string]().Title("Choose an element").Description("Press / to search by symbol or name.").
		Height(12).Options(options...).Value(&symbol)
	if err := run(huh.NewGroup(field)); err != nil {
		return "", err
	}

	return symbol, nil
}

func collectionForm(run ownerForm, edit *catalog.Edit, symbol string) error {
	sample := edit.Document.Collection[symbol]
	if sample == nil {
		sample = make(catalogdata.Object)
	}

	physical := nested(sample, "physical")
	radioactive := nested(sample, "radioactive")

	physicalFields := []editableField{
		textField(physical, "sampleState", "Sample form", "Example: cubicIngot", nil),
		textField(physical, "container", "Container", "Example: glassVial", nil),
		localizedField(physical, "description", "Description"),
		localizedField(physical, "allotrope", "Allotrope"),
		quantityField(physical, "weight", "mg", "Weight in mg"),
		quantityField(physical, "purity", "value", "Purity digits"),
		textField(physical, "acquiredDate", "Acquisition date", "YYYY-MM-DD", validateDate),
	}
	measurementFields := []editableField{
		textField(radioactive, "isotope", "Isotope mass number", "Leave blank for an ordinary element sample", nil),
		textField(radioactive, "sourceType", "Source type", "primary or secondary", validateSourceType),
	}

	var spectrumPath string

	spectrum := huh.NewInput().Title("New spectrum XML").
		Description("Path to the original measurement. Leave blank to keep the current spectrum.").
		Value(&spectrumPath)
	if err := run(
		editGroup(symbol+" · Physical sample", physicalFields),
		editGroup(symbol+" · Isotope and measurement", measurementFields, spectrum),
	); err != nil {
		return err
	}

	applyFields(physicalFields)
	applyFields(measurementFields)

	if len(physical) > 0 {
		sample["physical"] = physical
	}

	if len(radioactive) > 0 {
		sample["radioactive"] = radioactive
	}

	edit.Document.Collection[symbol] = sample

	if file := strings.TrimSpace(spectrumPath); file != "" {
		return edit.AttachSpectrum(symbol, file)
	}

	return nil
}

func wishlistForm(run ownerForm, edit *catalog.Edit, symbol string) error {
	entries := edit.Document.Wishlist[symbol]
	options := []huh.Option[int]{huh.NewOption("Add a candidate", -1)}

	for index, entry := range entries {
		candidate, err := catalogdata.ObjectValue(entry)
		if err != nil {
			return err
		}

		label := fmt.Sprintf("%d. %s %s · %s", index+1, symbol, stringValue(candidate["isotope"]), wishlistStatus(candidate))
		options = append(options, huh.NewOption(label, index))
	}

	index := -1
	if len(entries) > 0 {
		menu := huh.NewSelect[int]().Title(symbol + " · Wishlist").Options(options...).Value(&index)
		if err := run(huh.NewGroup(menu)); err != nil {
			return err
		}
	}

	candidate := make(catalogdata.Object)
	if index >= 0 {
		candidate = entries[index].(catalogdata.Object) // The list was validated when the menu was built.
	}

	fields := []editableField{
		textField(candidate, "isotope", "Isotope", "Example: 147 or 242/243/244. Leave blank if unspecified.", nil),
		textField(candidate, "sampleState", "Sample form", "Example: metal", nil),
		textField(candidate, "container", "Container", "Example: ampoule", nil),
		localizedField(candidate, "description", "Description"),
		textField(candidate, "link", "Seller URL", "https://…", validateURL),
	}
	originalStatus := stringValue(candidate["status"])
	status := originalStatus

	statusField := huh.NewSelect[string]().Title("Status").Options(
		huh.NewOption("Wanted", ""), huh.NewOption("Ordered", "ordered"), huh.NewOption("Shipping", "shipping"),
	).Value(&status)
	if err := run(editGroup(symbol+" · Wishlist candidate", fields, statusField)); err != nil {
		return err
	}

	applyFields(fields)

	if _, exists := candidate["isotope"]; !exists {
		candidate["isotope"] = ""
	}

	if status != originalStatus {
		setField(candidate, "status", status)
	}

	if index < 0 {
		entries = append(entries, candidate)
	} else {
		entries[index] = candidate
	}

	edit.Document.Wishlist[symbol] = entries

	return nil
}

func wishlistStatus(candidate catalogdata.Object) string {
	if status := stringValue(candidate["status"]); status != "" {
		return status
	}

	return "wanted"
}

type editableField struct {
	input *huh.Input
	apply func()
}

func editGroup(title string, fields []editableField, extra ...huh.Field) *huh.Group {
	inputs := make([]huh.Field, 0, len(fields)+len(extra))
	for _, field := range fields {
		inputs = append(inputs, field.input)
	}

	return huh.NewGroup(append(inputs, extra...)...).Title(title)
}

func applyFields(fields []editableField) {
	for _, field := range fields {
		field.apply()
	}
}

func textField(target catalogdata.Object, key, title, hint string, validate func(string) error) editableField {
	original := stringValue(target[key])
	value := original
	input := huh.NewInput().Title(title).Description(hint).Value(&value)

	if validate != nil {
		input.Validate(func(value string) error { return validate(strings.TrimSpace(value)) })
	}

	return editableField{input: input, apply: func() {
		if trimmed := strings.TrimSpace(value); trimmed != original {
			setField(target, key, trimmed)
		}
	}}
}

func localizedField(target catalogdata.Object, key, title string) editableField {
	if translations, ok := target[key].(catalogdata.Object); ok {
		return textField(translations, "en", title+" (English)", "Other translations stay as saved", nil)
	}

	return textField(target, key, title, "", nil)
}

var quantityPattern = regexp.MustCompile(`^~?(0|[1-9][0-9]*)(\.[0-9]+)?$`)

func quantityField(target catalogdata.Object, key, unit, title string) editableField {
	quantity, _ := target[key].(catalogdata.Object)
	original := ""

	if number, ok := quantity[unit].(json.Number); ok {
		original = number.String()

		if quantity["approx"] == true {
			original = "~" + original
		}
	}

	value := original
	input := huh.NewInput().Title(title).Description("Prefix with ~ for an estimate.").Value(&value).
		Validate(func(value string) error {
			if value = strings.TrimSpace(value); value != "" && !quantityPattern.MatchString(value) {
				return errors.New("enter a non-negative number, with an optional ~ prefix")
			}

			return nil
		})

	return editableField{input: input, apply: func() {
		switch value = strings.TrimSpace(value); value {
		case original:
		case "":
			delete(target, key)
		default:
			target[key] = catalogdata.Object{
				unit: json.Number(strings.TrimPrefix(value, "~")), "approx": strings.HasPrefix(value, "~"),
			}
		}
	}}
}

func nested(target catalogdata.Object, key string) catalogdata.Object {
	if object, ok := target[key].(catalogdata.Object); ok {
		return object
	}

	return make(catalogdata.Object)
}

func stringValue(value any) string {
	text, _ := value.(string)

	return text
}

func setField(target catalogdata.Object, key, value string) {
	if value == "" {
		delete(target, key)
	} else {
		target[key] = value
	}
}

func validateDate(value string) error {
	if value == "" {
		return nil
	}

	if _, err := time.Parse(time.DateOnly, value); err != nil {
		return errors.New("enter a date in YYYY-MM-DD format")
	}

	return nil
}

func validateSourceType(value string) error {
	switch value {
	case "", "primary", "secondary":
		return nil
	default:
		return errors.New("enter primary or secondary")
	}
}

func validateURL(value string) error {
	if value == "" {
		return nil
	}

	link, err := url.Parse(value)
	if err != nil || link.Host == "" || link.User != nil || (link.Scheme != "http" && link.Scheme != "https") {
		return errors.New("enter a complete HTTP or HTTPS URL")
	}

	return nil
}
