# Avance PC3 - Inspección, limpieza y verificación del dataset

## Contexto

| Campo | Detalle |
|---|---|
| Proyecto | TF-concu |
| Curso | Programación Concurrente y Distribuida |
| Entregable | PC3 |
| Dataset | NYC Yellow Taxi Trip Data |
| Archivo trabajado | `data/raw/yellow_tripdata_2015-01.csv` |
| Objetivo actual | Preparar y validar el dataset limpio para el modelo ML. |

## Estructura usada

| Ruta | Uso |
|---|---|
| `data/raw/` | Dataset original descargado. |
| `data/processed/` | Dataset limpio generado por Go. |
| `evidence/` | Evidencias, resúmenes y archivos de verificación. |
| `scripts/` | Scripts Python de inspección y verificación. |
| `cmd/pc3/` | Entrada principal de la aplicación Go para PC3. |
| `internal/data/` | Tipos, reglas de limpieza, estadísticas y carga concurrente. |

## Comandos ejecutados y resultados

### Inspección inicial del CSV original

```powershell
python scripts/inspect_raw_csv.py
```

Resultado de inspección inicial:

| Métrica | Valor |
|---|---:|
| Columnas detectadas | 19 |
| Filas analizadas | 100000 |
| wrong_column_count | 0 |
| parse_errors | 0 |
| invalid_dates | 0 |
| duration_le_0 | 105 |
| duration_lt_1 | 798 |
| duration_gt_180 | 60 |
| passenger_count_outside_1_6 | 66 |
| trip_distance_le_0 | 634 |
| trip_distance_gt_100 | 1 |
| pickup_latitude_outside_nyc | 1899 |
| pickup_longitude_outside_nyc | 1902 |
| dropoff_latitude_outside_nyc | 1848 |
| dropoff_longitude_outside_nyc | 1868 |
| fare_amount_le_0 | 72 |
| total_amount_le_0 | 44 |
| avg_speed_mph_lt_0_5 | 592 |
| avg_speed_mph_gt_80 | 55 |

Archivos generados:

- `evidence/raw_preview.csv`
- `evidence/raw_inspection_summary.json`

### Limpieza concurrente en Go

```powershell
go run ./cmd/pc3 -workers 8 -block-size 5000
```

Resultado:

| Métrica | Valor |
|---|---:|
| Input | `data/raw/yellow_tripdata_2015-01.csv` |
| Output | `data/processed/trips_clean.csv` |
| Workers | 8 |
| Block size | 5000 |
| Rows read | 12748986 |
| Rows valid | 12374056 |
| Rows invalid | 374930 |
| invalid_columns | 0 |
| invalid_parse | 0 |
| invalid_date | 15113 |
| invalid_duration | 98743 |
| invalid_passenger_count | 6206 |
| invalid_distance | 15514 |
| invalid_coordinates | 233458 |
| invalid_amount | 3431 |
| invalid_speed | 2465 |

Archivo generado:

- `evidence/cleaning_summary.json`

### Verificación con detector de carreras

```powershell
go run -race ./cmd/pc3 -workers 8 -block-size 5000
```

Resultado:

- La ejecución terminó correctamente.
- No se mostraron advertencias `WARNING: DATA RACE`.
- Se confirma que la limpieza concurrente no presentó condiciones de carrera durante la prueba.

### Verificación del CSV limpio

```powershell
python scripts/verify_clean_csv.py
```

Resultado:

| Métrica | Valor |
|---|---:|
| Header OK | true |
| Filas limpias leídas | 12374056 |
| Filas inválidas encontradas | 0 |
| matches_cleaning_summary | true |
| Retención | 97.05913866404747% |

Archivos generados:

- `evidence/clean_preview.csv`
- `evidence/clean_verification_summary.json`

## Reglas de limpieza aplicadas

- 19 columnas obligatorias.
- Fechas válidas.
- `dropoff_datetime` mayor que `pickup_datetime`.
- Duración entre 1 y 180 minutos.
- `passenger_count` entre 1 y 6.
- `trip_distance` mayor que 0 y menor o igual a 100.
- Latitudes entre 40.50 y 41.00.
- Longitudes entre -74.30 y -73.70.
- `fare_amount` mayor que 0.
- `total_amount` mayor que 0.
- `avg_speed_mph` entre 0.5 y 80.

## Interpretación breve

El dataset original está bien estructurado porque no presentó errores de columnas ni parseo en la muestra inicial de 100000 filas. Los principales problemas detectados fueron coordenadas fuera del rango de NYC y duraciones inválidas.

La limpieza concurrente permitió procesar más de 12 millones de registros usando 8 workers. Como resultado, el CSV limpio conserva 12,374,056 registros válidos, con una retención aproximada de 97.06%.

La verificación externa en Python confirmó 0 filas inválidas en el dataset limpio, y la comparación contra `evidence/cleaning_summary.json` coincidió con el conteo de filas válidas generado por Go.

## Estado actual

- Inspección inicial completada.
- Limpieza concurrente en Go completada.
- Verificación con `go run -race` completada.
- Verificación del CSV limpio con Python completada.
- Próximo paso: análisis exploratorio del dataset limpio en `evidence/eda/`.
