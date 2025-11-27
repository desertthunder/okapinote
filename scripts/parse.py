import argparse
from pathlib import Path

from bs4 import BeautifulSoup


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Parse an 'On This Day' HTML file into monthly Markdown fixtures."
    )
    parser.add_argument(
        "--html",
        default="fixtures/otd.html",
        help="Path to the source HTML (default: fixtures/otd.html)",
    )
    parser.add_argument(
        "--out-dir",
        default="fixtures",
        help="Directory for generated Markdown files (default: fixtures/)",
    )
    return parser.parse_args()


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


def write_markdown(
    out_dir: Path, monthly_data: dict[str, list[tuple[str, str]]]
) -> None:
    out_dir.mkdir(parents=True, exist_ok=True)
    for month, entries in monthly_data.items():
        filename = month_filename(month)
        path = out_dir / filename
        lines = [f"# {month}\n", "\n"]
        for day, event in entries:
            lines.append(f"- **{day}**: {event}\n")
        path.write_text("".join(lines), encoding="utf-8")


def main() -> None:
    args = parse_args()
    html_path = Path(args.html)
    if not html_path.exists():
        raise FileNotFoundError(f"HTML source not found: {html_path}")

    out_dir = Path(args.out_dir)
    data = extract_monthly_entries(html_path)
    if not data:
        raise RuntimeError(f"No monthly data extracted from {html_path}")

    write_markdown(out_dir, data)


if __name__ == "__main__":
    main()
