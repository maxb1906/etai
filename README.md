# Étai (nom provisoire)

**Audit en lecture seule des sauvegardes d'une machine Windows** — suite d'audit [Géomètre](https://github.com/maxb1906/geometre). Souvent le premier constat d'un audit de PME : « les sauvegardes tournent-elles, et sont-elles restaurables ? »

## Ce qui est vérifié

| Contrôle | Source |
|---|---|
| Logiciels de sauvegarde installés (Veeam, Acronis, Synology Active Backup, Macrium, Backup Exec, Arcserve, Datto, Iperius, UrBackup, Duplicati, Cobian, Cove, Altaro, NovaBACKUP…) | registre (programmes installés) |
| Dernier succès, échecs depuis, avertissements — **Sauvegarde Windows Server, Veeam Agent, Veeam Backup & Replication** | journaux d'événements (90 jours) |
| Clichés instantanés (« versions précédentes ») des volumes de données, ancienneté | WMI `Win32_Volume`, `Win32_ShadowCopy` (admin) |
| Règle 3-2-1, copie hors site, copie hors ligne ou immuable, date du dernier test de restauration | **déclaration** du technicien (YAML) |

Les autres logiciels sont détectés mais leur résultat n'est pas encore lisible : le rapport le dit (« issue non lisible ») au lieu de conclure. Sans inventaire lisible, Étai n'affirme jamais « aucune sauvegarde ».

## Utilisation

```
etai audit [--declaration declaration.yaml] [--stale-hours 48] [--days 7] [--save relevé.json]
etai analyse relevé.json [--declaration declaration.yaml]
etai declaration > declaration.yaml      # modèle commenté à remplir avec le client
```
Options communes : `--json f|-`, `--html f`, `--ticket f`, `--lang fr|nl|en`, `--data dossier`, `--quiet`, `--version`. Lancez en administrateur pour lire les clichés VSS et le journal de Sauvegarde Windows Server (sinon : lacunes explicites).

## Mode suite (console Géomètre)
`etai suite info --json` · `etai suite run --profile bilan …` (contrat suite v2, distant autorisé). Paramètres : `declaration` (chemin, facultatif — jamais de déclaration par défaut, pour ne pas appliquer celle d'un autre client), `stale_hours` (48), `days` (7).

## Données et réseau
Lecture seule, aucun accès réseau, aucune télémétrie. Rien n'est écrit hors du rapport (et de `--save`).

## Compilation
`make all` (gofmt, vet Linux/Windows amd64/arm64, tests, exe dans `dist/`), `make lint`. Validation réelle : [docs/RECETTE.md](docs/RECETTE.md).

## Licence
[GPL-3.0](LICENSE).
