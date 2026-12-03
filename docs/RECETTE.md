# Recette — Étai

Validé sur la devbox : classification des événements (WSB, Veeam), détection des logiciels (registre en mémoire), lecture des dates CIM, analyse et déclaration, conformité au contrat suite v2, compilation windows/amd64 et windows/arm64.

**À valider sur VM Windows :**
- [ ] Windows Server avec la fonctionnalité Sauvegarde Windows Server : sauvegarde réussie (événement 4), puis échec provoqué (destination absente) → `job.failing`. Vérifier le nom du canal `Microsoft-Windows-Backup` et les niveaux.
- [ ] Veeam Agent for Windows (gratuit) : événement 190 du journal « Veeam Agent » en succès, avertissement et échec ; vérifier que l'issue se lit bien dans les données (param2…).
- [ ] Veeam Backup & Replication (Community Edition) : journal « Veeam Backup », événement 190.
- [ ] Clichés VSS : volume D: avec clichés planifiés, volume E: sans ; exécution **sans** droits administrateur → lacune « VSS » et pas de faux constat.
- [ ] Windows 11 sans aucune sauvegarde → `none_workstation` ; Windows Server → `none` (critique).
- [ ] Bilan distant depuis la console Géomètre (profil `bilan`) une fois l'outil inscrit au registre du socle.
