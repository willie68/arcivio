# Entwicklung

So startet der aktuelle Quellbaum. Der Funktionsumfang steht in [status.md](status.md).

## Voraussetzungen

- Go 1.26 oder neuer
- Node.js, nur wenn die Oberfläche neu gebaut wird. Ein gebauter Client liegt in `backend/pkg/web/client`

## Dienst starten

```text
cd backend
go test ./...
go run ./cmd/service -c ./configs/service_local.yaml
```

Die lokale Konfiguration ersetzt `${logfile}` aus der Umgebung. Unter Windows den Wert mit Schrägstrichen setzen, zum Beispiel `C:/Temp/arcivio-service.log`.

Mit `backend/configs/service_local.yaml`:

- Health und Metriken: http://127.0.0.1:9480/livez
- Oberfläche und API: https://127.0.0.1:9443/

Das Zertifikat ist ein Testzertifikat. Der Browser warnt.

Ist die Nutzertabelle leer, legt der Dienst das Konto `admin` mit Passwort `admin` an. Die Oberfläche verlangt danach ein neues Passwort, mindestens 8 Zeichen und ungleich dem alten. `/api/v1` ohne JWT antwortet mit 401.

Konfiguration über `-c`. Ohne `-c` gilt `service.yaml` im Benutzerkonfigurationsverzeichnis unter `arcivio/service/`. Platzhalter `${name}` kommen aus der Umgebung. Laufzeitdaten liegen unter `backend/data/` und gehören nicht ins Git. Zum Zurücksetzen des Bootstrap die Datei `backend/data/arcivio.db` löschen und neu starten.

`scripts/start.cmd` startet das gebaute Binary mit derselben lokalen Konfiguration.

## Oberfläche bauen

Der Build schreibt nach `backend/pkg/web/client`:

```text
cd frontend
npm install
npm run build
```

`scripts/build.cmd` baut die Oberfläche, erzeugt Swagger und schreibt `backend/bin/arcivio.exe`.

Für die Entwicklung proxyt Vite `/auth`, `/api`, `/swagger`, `/livez` und `/readyz` nach `https://127.0.0.1:9443`. Der Go-Dienst muss laufen.

```text
cd frontend
npm run dev
```

Dann http://localhost:5173/.

## API ausprobieren

Die Bruno-Collection liegt in `bruno/`. Umgebung `local` passt zu `configs/service_local.yaml`. TLS-Prüfung in Bruno ausschalten oder `bru run --insecure --env local` verwenden. Details stehen in [bruno/README.md](../bruno/README.md).

Swagger erzeugen, aus `backend/`:

```text
swag init -d "./internal/adapter/inbound/http/apiv1" -g "../../../../../cmd/service/main.go" --parseDependency --parseDepth 2 -o "./api"
```
