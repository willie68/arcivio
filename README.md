<p align="center">
  <img src="frontend/src/assets/brand/lockup-light.png" alt="Arcivio" width="420">
</p>

# Arcivio

Arcivio ist ein Dokumentenmanagement für kleine Büros und einzelne Arbeitsplätze. Es nimmt beliebige Dateien auf, ordnet sie frei definierbaren Dokumenttypen zu und bewahrt die geschäftsrelevanten Inhalte in einem Archiv. Die archivierten Fassungen lassen sich aus den Containern lesen und weitergeben.

Eine Installation ist ein Programm. Der Server liefert die Oberfläche, die API und den Speicher. SQLite liegt in der Installation. Texterkennung, Volltext und Embeddings kommen von angeschlossenen Diensten.

Arcivio is a document system for small offices. One program stores files, document types and an append-only archive, with SQLite embedded in the installation.

## Arbeitsplatz

Nach der Anmeldung gibt es zwei Bereiche.

Der **Client** ist die tägliche Arbeit: Ablagen, Eingang, Dokumente, Suche, Vorschau und Archivstatus.

Die **Einstellungen** pflegen Benutzer, Rollen, Ablagen, Dokumenttypen und Anbindungen. Änderungen gelten sofort.

Die Oberfläche spricht Deutsch und Englisch.

## Dokumente

Eine **Ablage** ist ein Verzeichnis. Darin liegen die Dokumente dieser Ablage, ihr Index, abgeleitete Dateien und das Archiv. Das Verzeichnis lässt sich kopieren und an einer anderen Installation einhängen. Nach dem Einhängen sind die Dokumente nutzbar. Die Typkopien in der Ablage lassen sich in den Katalog übernehmen.

**Feldgruppen** bündeln Felder, die mehrere Dokumentarten gemeinsam haben, zum Beispiel Belegnummer, Betrag oder Parteien. Ein **Dokumenttyp** setzt solche Gruppen in eine feste Reihenfolge zusammen. Die Gruppe System gehört zu jedem Typ. Mitgeliefert werden System, Anhang und Aufbewahrung. Eine Feldgruppe, die ein Typ noch verwendet, lässt sich nicht löschen.

Felder haben einen der Werttypen `bool`, `int`, `decimal`, `double`, `text`, `multiline`, `datetime`, `intref` und `file`. `intref` verweist auf ein internes Objekt, `file` auf eine Datei in der Ablage.

Jedes Feld ist entweder **archival** oder **fluid**. Archival sind die Inhalte, die zur aufbewahrten Fassung gehören: Originaldatei, geschäftliche Festschreibungen, Aufbewahrung. Eine Änderung daran erzeugt eine neue Version. Fluid sind Ableitungen: erkannter Text, Embeddings, Vorschaubilder und vorbereitete PDF-Ansichten. Sie lassen sich ersetzen. Das Archivsiegel bleibt dabei unverändert.

## Archiv

Das Archiv einer Ablage besteht aus Volumes, die nur am Ende wachsen. Jede archivierte Version ist ein selbsttragendes Objekt: Identität, Typ zum Archivzeitpunkt, archival Felder, Originaldatei und Prüfsumme. Zum Lesen dieser Fassung reichen die Container.

Löschen hängt einen Löschsatz an das offene Volume. Alte Volumes bleiben unverändert. Abgeschlossene Volumes werden versiegelt und signiert. Die Wiederherstellung liest die Volumes in Reihenfolge und blendet gelöschte Fassungen aus.

Aufbewahrungsfristen und Zurückstellungen gehören zum Dokument. Steuerrelevante Löschungen laufen über ein Vier-Augen-Prinzip.

## Suche und Vorschau

Ein Suchfeld deckt Volltext, Phrasen, Platzhalter, Verknüpfungen, Felder und Bereiche ab. Ein zweiter Modus sucht über Embeddings. Jede Ablage hat einen eigenen Index. Eine Suche kann eine Ablage oder alle eingehängten Ablagen betreffen.

Bilder und PDF zeigt Arcivio direkt. E-Mail und Office-Dateien werden als PDF vorbereitet und als fluides Attribut abgelegt. Das Original bleibt unverändert.

## Zugang und Nachweis

Lokale Konten verwenden Argon2id. Arcivio ist selbst der OpenID-Provider: Authorization Code mit PKCE, Access-Token als RS256-JWT. Dieselben Token entstehen nach einer Anmeldung über Microsoft Entra ID oder Sign in with Apple.

Vier Rollen steuern den Zugang: Administrator, Archivar, Sachbearbeiter und Leser.

Fachliche Vorgänge schreibt Arcivio in ein eigenes Audit-Archiv mit Hash-Kette. Nur Administratoren sehen es. Das liefert technische Nachvollziehbarkeit für eine ordnungsgemäße Aufbewahrung. Verfahrensdokumentation bleibt organisatorisch. Hardware-WORM und TR-ESOR liegen außerhalb des Produkts.

## Schutz und Betrieb

Verschlüsselung gilt pro Ablage und wird bei der Anlage entschieden. Mit Masterpasswort ist das Ablageverzeichnis verschlüsselt (AES-256-GCM; der Schlüssel ist mit dem Passwort sowie ML-KEM-768 und X25519 gewrappt). Ohne Passwort bleibt das Verzeichnis lesbar, damit es sich einfach kopieren lässt. Die Instanzdaten und das Audit liegen davon getrennt.

Der Betrieb braucht eine eingebettete SQLite-Datei. Konfiguration liegt in YAML. Health, Metriken und die OpenAPI-Beschreibung gehören zum Dienst. Beim ersten Start entsteht das Konto `admin`; das Passwort muss bei der ersten Anmeldung geändert werden. Die Instanz legt dann die Ablage Default an.

## Dokumentation

- [PLAN.md](PLAN.md): Entwurf der Architektur
- [docs/status.md](docs/status.md): Entwicklungsstand im Quellbaum
- [docs/development.md](docs/development.md): Bauen, Tests und lokaler Start
- [docs/](docs/): Übersicht der weiteren Dokumente

Issues und Pull Requests auf [github.com/willie68/arcivio](https://github.com/willie68/arcivio). Änderungen an Forks liegen bei den jeweiligen Autorinnen und Autoren.

## Lizenz

[MIT License](LICENSE), Copyright 2026 Wilfried Klaas.

Die Software wird unverändert bereitgestellt, ohne Gewährleistung. Soweit gesetzlich zulässig, haftet der Autor für Schäden aus Nutzung oder Weiterentwicklung nur im gesetzlich zwingenden Umfang.
