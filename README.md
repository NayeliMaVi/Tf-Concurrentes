# TF-concu

Proyecto Go para el Entregable 1 / PC3.

## Requisitos

- Go 1.25
- Python 3

## Configuración

```powershell
python -m venv .venv
.venv\Scripts\Activate.ps1
pip install -r requirements.txt
```

## Descargar dataset

```powershell
python scripts/download_dataset.py
```

El script descarga `elemento/nyc-yellow-taxi-trip-data` con `kagglehub` y copia `yellow_tripdata_2015-01.csv` a `data/raw` si está disponible.

## Inspeccionar CSV original

```powershell
python scripts/inspect_raw_csv.py
```

## Verificar CSV limpio

```powershell
python scripts/verify_clean_csv.py
```

## Ejecutar

```powershell
go run ./cmd/pc3
```
