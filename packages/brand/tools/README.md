# Exporting Parcel

The source paths are in [folio.json](art/folio.json). The mark uses a 100-unit square. The 16-unit version is drawn separately. Each letter of the wordmark has an optical offset. [colors.json](../design/colors.json) defines the ramps and theme roles.

Run `python3 -B tools/export.py` from the brand directory on the build server. The exporter writes the assets in place and checks the resulting files. Use Python 3.13 with FontTools 4.69.1, uharfbuzz 0.57.0, librsvg 2.60 with `rsvg-convert`, and ImageMagick 7 with `magick`. Keep the supplied TTF sources and licences in [design/fonts](../design/fonts/).

## Files

- `logo/` contains the standalone symbol, wordmark and five compositions. The paths in `mark/parts.svg` are named `tab` and `pocket`.
- `icons/` contains the rounded app tile, Apple assets, Android adaptive layers and density folders, Windows ICO, Linux hicolor tree, toolbar and tray marks. The iOS PNGs are square and opaque.
- `web/` contains favicons, touch and web icons. Merge the entries in `manifest-icons.json` into the site manifest after setting the deployed paths.
- `banners/` contains README artwork, the social preview and the Open Graph image.
- `design/` contains the brand palette, font files, CSS and measured contrast values.
