**English** · [Русский](docs/ru/README.md) · [简体中文](docs/zh/README.md)

# Periodic Table of Elements

An offline-capable periodic table with 118 elements, a sample collection and RadiaCode spectra.

[Live demo](https://periodic.mamontov.tech) · [Maintainer guide](docs/README.md)

<table>
<tr>
<td><a href="docs/screenshots/demo-en.jpg"><img src="docs/screenshots/demo-en.jpg" width="270" alt="Periodic table"></a></td>
<td><a href="docs/screenshots/demo-en-element.jpg"><img src="docs/screenshots/demo-en-element.jpg" width="270" alt="Element card"></a></td>
<td><a href="docs/screenshots/demo-en-collection.jpg"><img src="docs/screenshots/demo-en-collection.jpg" width="270" alt="Collection sidebar"></a></td>
</tr>
</table>

## Quick start

Install Git, Docker with Compose 2.23.1+, and Make.

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
make local-up
```

Open [localhost:3003](http://localhost:3003). The local stack loads the public catalog and starts with an empty collection. Use `make local-down` to stop it and keep its data.

## Documentation

[Local development](docs/en/development.md) · [Tests](docs/en/testing.md) · [Collection](docs/en/collection.md) · [Server setup](docs/en/deployment.md) · [All guides](docs/README.md)

## Contributing

Found an error? [Open an issue](https://github.com/dmamontov/periodic-table/issues) with the element, the steps to reproduce or a source. Run `make check` before submitting a pull request.

## Data and license

Reference properties, safety labels, photos and production data come from public sources including PubChem, Wikipedia and the USGS Mineral Commodity Summaries. The production map uses [@svg-maps/world](https://github.com/VictorCazanave/svg-maps) (CC BY 4.0). The live demo's gamma spectra are the owner's measurements.

The project code uses the [MIT License](LICENSE). Reference data and images may have their own terms.
