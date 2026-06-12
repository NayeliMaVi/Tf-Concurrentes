from __future__ import annotations

import argparse
import csv
import json
from collections import defaultdict
from datetime import datetime
from pathlib import Path


DEFAULT_INPUT = Path("data/raw/yellow_tripdata_2015-01.csv")
EVIDENCE_DIR = Path("evidence")
PREVIEW_OUTPUT = EVIDENCE_DIR / "raw_preview.csv"
SUMMARY_OUTPUT = EVIDENCE_DIR / "raw_inspection_summary.json"

DATE_COLUMNS = ("tpep_pickup_datetime", "tpep_dropoff_datetime")
NUMERIC_COLUMNS = (
    "passenger_count",
    "trip_distance",
    "pickup_longitude",
    "pickup_latitude",
    "dropoff_longitude",
    "dropoff_latitude",
    "RateCodeID",
    "fare_amount",
    "total_amount",
)
RANGE_COLUMNS = (
    "passenger_count",
    "trip_distance",
    "duration_min",
    "pickup_latitude",
    "pickup_longitude",
    "dropoff_latitude",
    "dropoff_longitude",
    "fare_amount",
    "total_amount",
    "avg_speed_mph",
)
DATE_FORMATS = (
    "%Y-%m-%d %H:%M:%S",
    "%Y-%m-%dT%H:%M:%S",
)


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Inspect raw NYC taxi CSV without modifying or cleaning it."
    )
    parser.add_argument("--input", type=Path, default=DEFAULT_INPUT)
    parser.add_argument("--sample-size", type=int, default=100000)
    parser.add_argument("--preview-rows", type=int, default=10)
    return parser.parse_args()


def parse_datetime(value: str) -> datetime:
    value = value.strip()
    for date_format in DATE_FORMATS:
        try:
            return datetime.strptime(value, date_format)
        except ValueError:
            pass
    raise ValueError(f"invalid datetime: {value!r}")


def parse_float(value: str) -> float:
    return float(value.strip())


def new_ranges() -> dict[str, dict[str, float | int | None]]:
    return {
        column: {"min": None, "max": None, "sum": 0.0, "count": 0}
        for column in RANGE_COLUMNS
    }


def add_range(ranges: dict[str, dict[str, float | int | None]], name: str, value: float) -> None:
    current = ranges[name]
    current["min"] = value if current["min"] is None else min(current["min"], value)
    current["max"] = value if current["max"] is None else max(current["max"], value)
    current["sum"] += value
    current["count"] += 1


def finalize_ranges(
    ranges: dict[str, dict[str, float | int | None]]
) -> dict[str, dict[str, float | int | None]]:
    output = {}
    for name, values in ranges.items():
        count = values["count"]
        average = values["sum"] / count if count else None
        output[name] = {
            "min": values["min"],
            "max": values["max"],
            "average": average,
            "count": count,
        }
    return output


def require_columns(header: list[str], required_columns: tuple[str, ...]) -> None:
    missing = [column for column in required_columns if column not in header]
    if missing:
        raise ValueError(f"Missing required columns: {', '.join(missing)}")


def save_preview(header: list[str], rows: list[list[str]]) -> None:
    EVIDENCE_DIR.mkdir(parents=True, exist_ok=True)
    with PREVIEW_OUTPUT.open("w", newline="", encoding="utf-8") as preview_file:
        writer = csv.writer(preview_file)
        writer.writerow(header)
        writer.writerows(rows)


def inspect_csv(input_path: Path, sample_size: int, preview_rows: int) -> dict:
    if sample_size < 1:
        raise ValueError("--sample-size must be greater than 0")
    if preview_rows < 0:
        raise ValueError("--preview-rows must be 0 or greater")
    if not input_path.exists():
        raise FileNotFoundError(f"Input CSV not found: {input_path}")
    if not input_path.is_file():
        raise ValueError(f"Input path is not a file: {input_path}")

    counters = defaultdict(int)
    ranges = new_ranges()
    preview = []

    with input_path.open("r", newline="", encoding="utf-8") as csv_file:
        reader = csv.reader(csv_file)
        try:
            header = next(reader)
        except StopIteration as exc:
            raise ValueError(f"Input CSV is empty: {input_path}") from exc

        require_columns(header, DATE_COLUMNS + NUMERIC_COLUMNS)
        column_index = {name: index for index, name in enumerate(header)}

        for row in reader:
            if len(preview) < preview_rows:
                preview.append(row)

            if counters["rows_analyzed"] >= sample_size:
                continue

            counters["rows_analyzed"] += 1

            if len(row) != len(header):
                counters["wrong_column_count"] += 1
                counters["parse_errors"] += 1
                continue

            try:
                pickup_datetime = parse_datetime(row[column_index["tpep_pickup_datetime"]])
                dropoff_datetime = parse_datetime(row[column_index["tpep_dropoff_datetime"]])
            except ValueError:
                counters["invalid_dates"] += 1
                counters["parse_errors"] += 1
                continue

            numeric_values = {}
            try:
                for column in NUMERIC_COLUMNS:
                    numeric_values[column] = parse_float(row[column_index[column]])
            except ValueError:
                counters["parse_errors"] += 1
                continue

            duration_min = (dropoff_datetime - pickup_datetime).total_seconds() / 60
            trip_distance = numeric_values["trip_distance"]
            avg_speed_mph = None
            if duration_min > 0:
                avg_speed_mph = trip_distance / (duration_min / 60)

            for column in NUMERIC_COLUMNS:
                if column in ranges:
                    add_range(ranges, column, numeric_values[column])
            add_range(ranges, "duration_min", duration_min)
            if avg_speed_mph is not None:
                add_range(ranges, "avg_speed_mph", avg_speed_mph)

            passenger_count = numeric_values["passenger_count"]
            pickup_longitude = numeric_values["pickup_longitude"]
            pickup_latitude = numeric_values["pickup_latitude"]
            dropoff_longitude = numeric_values["dropoff_longitude"]
            dropoff_latitude = numeric_values["dropoff_latitude"]
            fare_amount = numeric_values["fare_amount"]
            total_amount = numeric_values["total_amount"]

            if duration_min <= 0:
                counters["duration_le_0"] += 1
            if duration_min < 1:
                counters["duration_lt_1"] += 1
            if duration_min > 180:
                counters["duration_gt_180"] += 1
            if passenger_count < 1 or passenger_count > 6:
                counters["passenger_count_outside_1_6"] += 1
            if trip_distance <= 0:
                counters["trip_distance_le_0"] += 1
            if trip_distance > 100:
                counters["trip_distance_gt_100"] += 1
            if pickup_latitude < 40.50 or pickup_latitude > 41.00:
                counters["pickup_latitude_outside_nyc"] += 1
            if dropoff_latitude < 40.50 or dropoff_latitude > 41.00:
                counters["dropoff_latitude_outside_nyc"] += 1
            if pickup_longitude < -74.30 or pickup_longitude > -73.70:
                counters["pickup_longitude_outside_nyc"] += 1
            if dropoff_longitude < -74.30 or dropoff_longitude > -73.70:
                counters["dropoff_longitude_outside_nyc"] += 1
            if fare_amount <= 0:
                counters["fare_amount_le_0"] += 1
            if total_amount <= 0:
                counters["total_amount_le_0"] += 1
            if avg_speed_mph is not None and avg_speed_mph < 0.5:
                counters["avg_speed_mph_lt_0_5"] += 1
            if avg_speed_mph is not None and avg_speed_mph > 80:
                counters["avg_speed_mph_gt_80"] += 1

    save_preview(header, preview)

    summary = {
        "input": str(input_path),
        "sample_size": sample_size,
        "preview_rows": preview_rows,
        "columns": {
            "count": len(header),
            "names": header,
        },
        "rows_analyzed": counters["rows_analyzed"],
        "suspected_problems": {
            "wrong_column_count": counters["wrong_column_count"],
            "parse_errors": counters["parse_errors"],
            "invalid_dates": counters["invalid_dates"],
            "duration_le_0": counters["duration_le_0"],
            "duration_lt_1": counters["duration_lt_1"],
            "duration_gt_180": counters["duration_gt_180"],
            "passenger_count_outside_1_6": counters["passenger_count_outside_1_6"],
            "trip_distance_le_0": counters["trip_distance_le_0"],
            "trip_distance_gt_100": counters["trip_distance_gt_100"],
            "pickup_latitude_outside_nyc": counters["pickup_latitude_outside_nyc"],
            "pickup_longitude_outside_nyc": counters["pickup_longitude_outside_nyc"],
            "dropoff_latitude_outside_nyc": counters["dropoff_latitude_outside_nyc"],
            "dropoff_longitude_outside_nyc": counters["dropoff_longitude_outside_nyc"],
            "fare_amount_le_0": counters["fare_amount_le_0"],
            "total_amount_le_0": counters["total_amount_le_0"],
            "avg_speed_mph_lt_0_5": counters["avg_speed_mph_lt_0_5"],
            "avg_speed_mph_gt_80": counters["avg_speed_mph_gt_80"],
        },
        "numeric_ranges": finalize_ranges(ranges),
        "outputs": {
            "preview_csv": str(PREVIEW_OUTPUT),
            "summary_json": str(SUMMARY_OUTPUT),
        },
    }

    EVIDENCE_DIR.mkdir(parents=True, exist_ok=True)
    with SUMMARY_OUTPUT.open("w", encoding="utf-8") as summary_file:
        json.dump(summary, summary_file, indent=2)
        summary_file.write("\n")

    return summary


def print_summary(summary: dict) -> None:
    print("CSV columns")
    print(f"  Count: {summary['columns']['count']}")
    print("  Names:")
    for column in summary["columns"]["names"]:
        print(f"    - {column}")

    print("\nPreview saved")
    print(f"  {summary['outputs']['preview_csv']}")

    print("\nRows analyzed")
    print(f"  {summary['rows_analyzed']}")

    print("\nSuspected problems")
    for name, value in summary["suspected_problems"].items():
        print(f"  {name}: {value}")

    print("\nNumeric ranges")
    for name, values in summary["numeric_ranges"].items():
        print(
            f"  {name}: min={values['min']} max={values['max']} "
            f"avg={values['average']} count={values['count']}"
        )

    print("\nOutput files generated")
    for output_path in summary["outputs"].values():
        print(f"  {output_path}")


def main() -> int:
    args = parse_args()
    try:
        summary = inspect_csv(args.input, args.sample_size, args.preview_rows)
    except (OSError, ValueError, csv.Error) as exc:
        print(f"Error: {exc}")
        return 1

    print_summary(summary)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
