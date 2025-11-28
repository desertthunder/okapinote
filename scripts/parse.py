import argparse
from pathlib import Path
from urllib.error import URLError
from urllib.request import Request, urlopen

from bs4 import BeautifulSoup


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="Parse 'On This Day' HTML into Markdown fixtures or corpuses."
    )
    subparsers = parser.add_subparsers(dest="command", required=True)

    md_parser = subparsers.add_parser(
        "markdown",
        help="Generate monthly Markdown files (jan.md, feb.md, ...).",
    )
    md_parser.add_argument(
        "--html",
        default="fixtures/otd.html",
        help="Path to the source HTML (default: fixtures/otd.html)",
    )
    md_parser.add_argument(
        "--out-dir",
        default="fixtures",
        help="Directory for generated Markdown files (default: fixtures/)",
    )
    md_parser.set_defaults(func=run_markdown)

    corpus_parser = subparsers.add_parser(
        "corpus", help="Generate per-month corpuses for testing."
    )
    corpus_parser.add_argument(
        "--html",
        default="fixtures/otd.html",
        help="Path to the source HTML (default: fixtures/otd.html)",
    )
    corpus_parser.add_argument(
        "--out-dir",
        default="fixtures/corpuses",
        help="Directory where per-month corpuses will be created.",
    )
    corpus_parser.set_defaults(func=run_corpuses)

    fetch_parser = subparsers.add_parser(
        "fetch",
        help="Download the latest 'On This Day' article and store it as HTML.",
    )
    fetch_parser.add_argument(
        "--url",
        default="https://archive.nytimes.com/learning.blogs.nytimes.com/on-this-day/",
        help="Source URL for the article (default: the NYT On This Day archive)",
    )
    fetch_parser.add_argument(
        "--out",
        default="fixtures/otd.html",
        help="Destination path for the downloaded HTML (default: fixtures/otd.html)",
    )
    fetch_parser.set_defaults(func=run_fetch)

    return parser


def month_filename(month: str) -> str:
    return f"{month[:3].lower()}.md"


def extract_monthly_entries(html_path: Path) -> dict[str, list[tuple[str, str]]]:
    with html_path.open("r", encoding="utf-8") as fp:
        soup = BeautifulSoup(fp, "html.parser")

    monthly: dict[str, list[tuple[str, str]]] = {}
    for table in soup.find_all("table", class_="entry"):
        header = table.find("th")
        if not header:
            continue
        month_name = header.get_text(strip=True)
        if not month_name:
            continue

        entries: list[tuple[str, str]] = []
        for row in table.find_all("tr"):
            day_cell = row.find("td", class_="otdDay")
            event_cell = row.find("td", class_="otdEvt")
            if not day_cell or not event_cell:
                continue
            day_text = day_cell.get_text(strip=True)
            event_text = " ".join(event_cell.get_text(strip=True).split())
            if day_text:
                entries.append((day_text, event_text))

        if entries:
            monthly[month_name] = entries

    return monthly


def run_markdown(args: argparse.Namespace) -> None:
    monthly_data = extract_monthly_entries(Path(args.html))
    if not monthly_data:
        raise RuntimeError("No monthly data extracted from HTML.")
    out_dir = Path(args.out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)
    for month, entries in monthly_data.items():
        filename = month_filename(month)
        path = out_dir / filename
        lines = [f"# {month}\n", "\n"]
        for day, event in entries:
            lines.append(f"- **{day}**: {event}\n")
        path.write_text("".join(lines), encoding="utf-8")


def run_corpuses(args: argparse.Namespace) -> None:
    monthly_data = extract_monthly_entries(Path(args.html))
    if not monthly_data:
        raise RuntimeError("No monthly data extracted from HTML.")
    out_dir = Path(args.out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)
    for month, entries in monthly_data.items():
        slug = month[:3].lower()
        month_dir = out_dir / slug
        month_dir.mkdir(parents=True, exist_ok=True)
        for day, event in entries:
            filename = f"{day.zfill(2)}.md"
            path = month_dir / filename
            content = f"# {month} {day}\n\n{event}\n"
            path.write_text(content, encoding="utf-8")


def run_fetch(args: argparse.Namespace) -> None:
    request = Request(args.url, headers={"User-Agent": "go-search-fetcher/1.0"})
    try:
        with urlopen(request) as response:  # nosec B310 - trusted NYT URL
            page_html = response.read()
    except URLError as exc:
        raise RuntimeError(f"Failed to fetch On This Day article: {exc}") from exc

    soup = BeautifulSoup(page_html, "html.parser")
    article = soup.find("article", id="entry-37827")
    if article is None:
        raise RuntimeError("Unable to locate the On This Day article in the fetched HTML.")

    output_path = Path(args.out)
    output_path.parent.mkdir(parents=True, exist_ok=True)
    output_path.write_text(str(article), encoding="utf-8")


def main() -> None:
    parser = build_parser()
    args = parser.parse_args()
    html_path = getattr(args, "html", None)
    if html_path is not None:
        path = Path(html_path)
        if not path.exists():
            raise FileNotFoundError(f"HTML source not found: {path}")
    args.func(args)


if __name__ == "__main__":
    main()
