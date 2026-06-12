from pathlib import Path
import shutil

import kagglehub

DATASET = "elemento/nyc-yellow-taxi-trip-data"
TARGET_FILE = "yellow_tripdata_2015-01.csv"
RAW_DIR = Path("data/raw")


def main() -> None:
    RAW_DIR.mkdir(parents=True, exist_ok=True)

    dataset_path = Path(kagglehub.dataset_download(DATASET))
    csv_files = sorted(dataset_path.rglob("*.csv"))

    target = next((path for path in csv_files if path.name == TARGET_FILE), None)
    if target is None:
        print("No se encontró yellow_tripdata_2015-01.csv.")
        print("CSVs encontrados:")
        for csv_file in csv_files:
            print(csv_file)
        return

    destination = RAW_DIR / TARGET_FILE
    shutil.copy2(target, destination)
    print(f"Copiado: {destination}")


if __name__ == "__main__":
    main()