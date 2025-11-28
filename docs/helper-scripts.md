# Helper Scripts (`scripts/`)

## Refreshing "On This Day" fixtures

Use the helper script in `scripts/parse.py` to download the latest New York Times "On This Day" article and save it for the Markdown/corpus generators:

```sh
python scripts/parse.py fetch --out fixtures/otd.html
```

The `fetch` subcommand downloads the archive page, extracts the `<article id="entry-37827">` element, and writes it to `fixtures/otd.html`.
After refreshing the HTML you can run `python scripts/parse.py markdown` or `python scripts/parse.py corpus` to regenerate downstream fixtures.

For quick trial runs, the repo includes per-month Markdown fixtures in `fixtures/*.md` (e.g., `fixtures/jan.md`, `fixtures/feb.md`).
You can index one of them and experiment with queries without preparing your own notes:

```sh
okapinote index fixtures/jan.md --index /tmp/otd-jan.json
okapinote search "moon landing" --index /tmp/otd-jan.json
```

When you want to traverse the entire directory of fixtures (every month at once), point `okapinote index` at the directory root; the command walks all nested Markdown files automatically:

```sh
okapinote index fixtures --index /tmp/otd-all.json
okapinote search "\"civil rights\"" --index /tmp/otd-all.json --limit 5
```
