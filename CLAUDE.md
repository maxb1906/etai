# CLAUDE.md — Étai (slug provisoire)

Audit des sauvegardes, suite Géomètre. Cadrage : ~/projets/pistes/docs/cadrages/etai.md.

- Lecture seule stricte (registre, journaux, WMI) ; aucun accès réseau.
- Accès système via `winutil.Registry`, `winutil.EventSource` et l'interface `collect.VSS` : faux dans les tests (MemRegistry, FakeEvents).
- Ne jamais conclure sans données : inventaire illisible → lacune, pas « aucune sauvegarde ».
- Textes : `python3 tools/locales.py` (source des catalogues FR/NL/EN) ; chaque constat a ses clés `etai.f.*`, `.d.*`, `.r.*`.
- Avant de commiter : `make all lint`.
