# Entwicklungsstand

Stand: 23. Dezember 2026.

Dieses Dokument beschreibt, was im Quellbaum läuft. Das Zielbild steht in [PLAN.md](../PLAN.md). Die Produktbeschreibung steht in der [README](../README.md).

## Läuft

- Go-Dienst mit Clean Architecture, Chi, samber/do und eingebettetem SQLite
- Health (`/livez`, `/readyz`), optionale Metriken, Swagger unter `/swagger/`
- Oberfläche (Vue 3, PrimeVue Aura, Deutsch und Englisch) im Binary
- Interner OpenID-Provider unter `/auth`: Authorization Code mit PKCE, Argon2id, RS256-JWT
- Bootstrap-Konto `admin` / `admin` mit Pflicht zum Passwortwechsel
- Profil und Passwortwechsel des angemeldeten Kontos
- Benutzerverwaltung für die Rolle `admin`: Liste, Präfixfilter, Anlegen mit Einmalpasswort, Bearbeiten, Zurücksetzen, Löschen
- Rollenkatalog `admin`, `archivist`, `clerk`, `reader` (nur Lesen, nur für `admin`)
- Feldgruppen: Anlegen, Ändern, Löschen. Mitgelieferte Gruppen `system`, `attachment` und `retention` sind schreibgeschützt und verwenden die Katalog-Werttypen
- Dokumenttypen: geordnete Feldgruppen, Gruppe System fest, Export und Import als JSON. Eine benutzte Feldgruppe lässt sich nicht löschen
- Einstellungen: Benutzer, Rollen, Feldgruppen, Typen. Hilfe rechts, live, ohne Speichern-Knopf

Die genannten APIs prüfen die Rolle `admin`. Feiner geschnittene Rechte gibt es noch nicht.

## Sichtbar, aber noch ohne Fachfunktion

- Client-Start: Filter, Ablagenliste und Status sind Platzhalter
- Einstellungen Ablagen und externe Systeme sind Platzhalter
- Hilfe im Kopf öffnet die README auf GitHub

## Als Modell vorhanden, nicht angeschlossen

- Werte, Dateiverweise und interne Referenzen in `domain/models`
- Signiertes Dokument (RFC 8785, externer RSA-Schlüssel) als Bibliothek, ohne Archiv-Volumes
- Domäne `document` antwortet nur auf einen Store-Ping

## Als Nächstes

Ablagen: selbsttragendes Verzeichnis, Default-Ablage beim ersten Start, optionales Masterpasswort nur bei der Anlage, Zuordnung von Typen.

Danach folgen Dokumente in der Ablage, Archiv-Volumes, Audit, Verschlüsselung, Extraktion und Suche, Vorschau, Anmeldung über Entra und Apple, und die zugehörigen Masken im Client. Die Reihenfolge und die fachlichen Regeln stehen in [PLAN.md](../PLAN.md).
