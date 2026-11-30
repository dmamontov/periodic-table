package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/dmamontov/periodic-table/apps/backend/internal/config"
	"github.com/spf13/cobra"
)

type collectionDraft struct {
	path     string
	original []byte
	fields   map[string]json.RawMessage
	samples  map[string]json.RawMessage
	elements []draftElement
}

type draftElement struct {
	Symbol string            `json:"symbol"`
	Name   map[string]string `json:"name"`
}

func newCollectionCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "collection [SYMBOL]", Short: "Edit or remove a private collection entry", Args: cobra.MaximumNArgs(1)}
	draft := cmd.Flags().String("draft", "", "private draft directory")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		directory, err := defaultDraft(*draft)
		if err != nil {
			return err
		}

		path := filepath.Join(directory, "catalog.json")

		symbol := ""
		if len(args) == 1 {
			symbol = args[0]
		}

		reader, ok := cmd.InOrStdin().(*bufio.Reader)
		if !ok {
			reader = bufio.NewReader(cmd.InOrStdin())
		}

		return manageCollection(cmd.Context(), path, symbol, reader, cmd.OutOrStdout(), func(path string) error {
			return openEditor(cmd.Context(), path, cmd.OutOrStdout(), cmd.ErrOrStderr())
		})
	}

	return cmd
}

func loadCollectionDraft(path string) (*collectionDraft, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- The owner selects the local draft directory.
	if err != nil {
		return nil, err
	}

	draft := &collectionDraft{path: path, original: data}
	if err := json.Unmarshal(data, &draft.fields); err != nil {
		return nil, err
	}

	if err := json.Unmarshal(draft.fields["collection"], &draft.samples); err != nil || draft.samples == nil {
		return nil, errors.New("draft catalog.json must contain a collection object")
	}

	if err := json.Unmarshal(draft.fields["elements"], &draft.elements); err != nil || len(draft.elements) == 0 {
		return nil, errors.New("draft catalog.json must contain elements")
	}

	return draft, nil
}

func manageCollection(ctx context.Context, path, initial string, in *bufio.Reader, out io.Writer, edit func(string) error) error {
	for query := initial; ; query = "" {
		draft, err := loadCollectionDraft(path)
		if err != nil {
			return err
		}

		if query == "" {
			fmt.Fprintf(out, "Element symbol or name (%d/%d in collection, Enter to exit): ", len(draft.samples), len(draft.elements))

			query, err = readChoice(ctx, in)
			if err != nil || query == "" {
				return err
			}
		}

		element, found := draft.find(query)
		if !found {
			if initial != "" {
				return fmt.Errorf("unknown element %q", query)
			}

			fmt.Fprintf(out, "Unknown element %q\n", query)

			continue
		}

		if err := manageEntry(ctx, draft, element, in, out, edit); err != nil || initial != "" {
			return err
		}
	}
}

func (draft *collectionDraft) find(query string) (draftElement, bool) {
	for _, el := range draft.elements {
		if strings.EqualFold(el.Symbol, query) {
			return el, true
		}
	}

	for _, el := range draft.elements {
		for _, name := range el.Name {
			if strings.EqualFold(name, query) {
				return el, true
			}
		}
	}

	return draftElement{}, false
}

func manageEntry(
	ctx context.Context, draft *collectionDraft, element draftElement, in *bufio.Reader, out io.Writer, edit func(string) error,
) error {
	current, exists := draft.samples[element.Symbol]
	fmt.Fprintf(out, "%s (%s)\n", element.Symbol, element.Name["en"])

	if exists {
		fmt.Fprint(out, "Edit [e], delete [d], or Enter to go back: ")
	} else {
		fmt.Fprint(out, "Add [e], or Enter to go back: ")
	}

	action, err := readChoice(ctx, in)
	if err != nil {
		return err
	}

	switch strings.ToLower(action) {
	case "":
		return nil
	case "e":
		entry, err := editEntry(current, filepath.Dir(draft.path), edit)
		if err != nil {
			return err
		}

		if entry == nil {
			return nil
		}

		draft.samples[element.Symbol] = entry
	case "d":
		if !exists {
			return errors.New("element is not in the collection")
		}

		fmt.Fprintf(out, "Delete %s from the draft? [y/N]: ", element.Symbol)

		confirmed, err := readChoice(ctx, in)
		if err != nil || (!strings.EqualFold(confirmed, "y") && !strings.EqualFold(confirmed, "yes")) {
			return err
		}

		delete(draft.samples, element.Symbol)
	default:
		return fmt.Errorf("unknown collection action %q", action)
	}

	if err := draft.save(); err != nil {
		return err
	}

	fmt.Fprintln(out, "Draft saved. Import and publish it to update the site.")

	return nil
}

func readChoice(ctx context.Context, in *bufio.Reader) (string, error) {
	type result struct {
		line string
		err  error
	}

	ready := make(chan result, 1)

	go func() {
		line, err := in.ReadString('\n')
		if err == io.EOF {
			err = nil
		}

		ready <- result{strings.TrimSpace(line), err}
	}()

	select {
	case choice := <-ready:
		return choice.line, choice.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func editEntry(current json.RawMessage, directory string, edit func(string) error) (json.RawMessage, error) {
	isNew := len(current) == 0
	if isNew {
		current = json.RawMessage("{}")
	}

	original, err := json.MarshalIndent(current, "", "  ")
	if err != nil {
		return nil, err
	}

	staging, err := os.MkdirTemp(directory, ".collection-edit-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(staging)

	path := filepath.Join(staging, "entry.json")
	if err := os.WriteFile(path, append(original, '\n'), 0600); err != nil {
		return nil, err
	}

	if err := edit(path); err != nil {
		return nil, err
	}

	updated, err := os.ReadFile(path) // #nosec G304 -- This file is created in the draft staging directory.
	if err != nil {
		return nil, err
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal(updated, &object); err != nil || object == nil {
		return nil, errors.New("a collection entry must be a JSON object")
	}

	if !isNew && bytes.Equal(bytes.TrimSpace(updated), original) {
		return nil, nil
	}

	return json.RawMessage(updated), nil
}

func openEditor(ctx context.Context, path string, stdout, stderr io.Writer) error {
	editor := config.Value("VISUAL", config.Value("EDITOR", "vi"))
	command := exec.CommandContext(ctx, "sh", "-c", editor+` "$1"`, "periodic-editor", path) // #nosec G204 -- Owner-selected local editor.
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, stdout, stderr

	return command.Run()
}

func (draft *collectionDraft) save() error {
	lockPath := draft.path + ".lock"

	lock, err := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600) // #nosec G304 -- Local draft lock.
	if err != nil {
		return fmt.Errorf("lock collection draft: %w", err)
	}
	defer os.Remove(lockPath)

	if err := lock.Close(); err != nil {
		return err
	}

	data, err := os.ReadFile(draft.path)
	if err != nil {
		return err
	}

	if !bytes.Equal(data, draft.original) {
		return errors.New("collection draft changed during editing; reopen it before saving")
	}

	samples, err := json.Marshal(draft.samples)
	if err != nil {
		return err
	}

	draft.fields["collection"] = samples

	data, err = json.MarshalIndent(draft.fields, "", "  ")
	if err != nil {
		return err
	}

	return writeAtomic(draft.path, append(data, '\n'), 0600)
}
