# Source des catalogues FR/NL/EN d'Étai : python3 tools/locales.py
import json, os
K = {}
def k(key, fr, nl, en): K["etai."+key] = (fr, nl, en)
k("title","Étai — audit des sauvegardes","Étai — audit van back-ups","Étai — backup audit")
k("report","Audit des sauvegardes","Audit van back-ups","Backup audit")
k("cmd.audit","Relever et analyser les sauvegardes de cette machine","Back-ups van deze machine verzamelen en analyseren","Collect and analyse this machine's backups")
k("cmd.analyse","Analyser un relevé enregistré (hors ligne)","Een opgeslagen momentopname analyseren (offline)","Analyse a saved snapshot (offline)")
k("cmd.declaration","Afficher un modèle de déclaration (3-2-1, test de restauration)","Een model van verklaring tonen (3-2-1, hersteltest)","Print a declaration template (3-2-1, restore test)")
k("err.args","argument inattendu","onverwacht argument","unexpected argument")
k("err.snapshot","indiquez un fichier de relevé","geef een momentopnamebestand op","give one snapshot file")
k("yes","oui","ja","yes"); k("no","non","nee","no")
k("limit.decl","Règle 3-2-1, copie hors ligne et test de restauration non évalués : aucune déclaration fournie (etai declaration).","3-2-1-regel, offline kopie en hersteltest niet beoordeeld: geen verklaring opgegeven (etai declaration).","3-2-1 rule, offline copy and restore test not assessed: no declaration supplied (etai declaration).")
k("gap.products","Inventaire des logiciels de sauvegarde","Inventaris van back-upsoftware","Backup software inventory")
k("gap.events","Journaux des travaux de sauvegarde","Logboeken van back-uptaken","Backup job event logs")
k("gap.events_kind","Journal des travaux %s","Takenlogboek %s","%s job log")
k("gap.vss","Volumes et clichés instantanés (VSS)","Volumes en schaduwkopieën (VSS)","Volumes and shadow copies (VSS)")
k("reason.not_admin","droits administrateur nécessaires","beheerdersrechten vereist","administrator rights required")
k("reason.not_windows","disponible uniquement sous Windows","alleen beschikbaar onder Windows","available on Windows only")
k("reason.error","erreur de lecture","leesfout","read error")
k("reason.not_collected","non relevé","niet verzameld","not collected")
k("kind.wsb","Sauvegarde Windows Server","Windows Server Back-up","Windows Server Backup")
k("kind.veeam-agent","Veeam Agent","Veeam Agent","Veeam Agent")
k("kind.veeam-br","Veeam Backup & Replication","Veeam Backup & Replication","Veeam Backup & Replication")
k("role.workstation","poste de travail","werkpost","workstation"); k("role.server","serveur","server","server"); k("role.dc","contrôleur de domaine","domeincontroller","domain controller")
k("outcome.success","réussi","geslaagd","success"); k("outcome.warning","avertissement","waarschuwing","warning"); k("outcome.failure","échec","mislukt","failure")
k("status.read","issue des travaux lue","resultaat van taken gelezen","job outcome read")
k("status.unread","issue non lisible (vérifier dans la console du logiciel)","resultaat niet leesbaar (controleer in de console van de software)","outcome not readable (check in the product console)")
for a,v in {"s.machine":("Machine","Machine","Machine"),"s.products":("Logiciels de sauvegarde","Back-upsoftware","Backup software"),
 "s.jobs":("Derniers travaux (journaux)","Laatste taken (logboeken)","Latest jobs (event logs)"),"s.vss":("Volumes et clichés instantanés","Volumes en schaduwkopieën","Volumes and shadow copies"),
 "s.decl":("Déclaration du technicien","Verklaring van de technicus","Technician's declaration"),
 "k.host":("Machine","Machine","Machine"),"k.role":("Rôle","Rol","Role"),"k.collected":("Relevé du","Momentopname van","Collected on"),"k.decl":("Déclaration","Verklaring","Declaration"),
 "k.copies":("Copies (production comprise)","Kopieën (productie inbegrepen)","Copies (production included)"),"k.supports":("Types de supports","Soorten media","Media types"),
 "k.offsite":("Copie hors site","Kopie buiten de site","Off-site copy"),"k.offline":("Copie hors ligne ou immuable","Offline of onveranderlijke kopie","Offline or immutable copy"),
 "k.restore":("Dernier test de restauration","Laatste hersteltest","Last restore test"),"k.tool":("Solution","Oplossing","Solution"),"k.note":("Remarque","Opmerking","Note"),
 "c.product":("Logiciel","Software","Software"),"c.version":("Version","Versie","Version"),"c.publisher":("Éditeur","Uitgever","Publisher"),"c.status":("Suivi","Opvolging","Monitoring"),
 "c.date":("Date","Datum","Date"),"c.kind":("Solution","Oplossing","Solution"),"c.outcome":("Issue","Resultaat","Outcome"),"c.event":("Événement","Gebeurtenis","Event"),"c.detail":("Détail","Detail","Detail"),
 "c.volume":("Volume","Volume","Volume"),"c.fs":("Système de fichiers","Bestandssysteem","File system"),"c.size":("Taille","Grootte","Size"),"c.free":("Libre","Vrij","Free"),
 "c.shadows":("Clichés","Schaduwkopieën","Shadow copies"),"c.newest":("Plus récent","Meest recent","Newest")}.items(): k(a,*v)
F = {
 "none": (("Aucune sauvegarde détectée sur ce serveur","Geen back-up gevonden op deze server","No backup found on this server"),
  ("Aucun logiciel de sauvegarde connu ni travail de Sauvegarde Windows Server : en cas de panne ou de rançongiciel, les données de ce serveur sont perdues.","Geen bekende back-upsoftware en geen Windows Server Back-up-taak: bij een defect of ransomware gaan de gegevens van deze server verloren.","No known backup software and no Windows Server Backup job: after a failure or ransomware, this server's data is lost."),
  ("Mettre en place une sauvegarde (Veeam Agent gratuit, Sauvegarde Windows Server vers un NAS…) ; si elle est faite par le NAS ou l'hyperviseur, le déclarer (centralisee: true).","Zet een back-up op (gratis Veeam Agent, Windows Server Back-up naar een NAS…); als die door de NAS of hypervisor gebeurt, verklaar dit (centralisee: true).","Set up a backup (free Veeam Agent, Windows Server Backup to a NAS…); if it is done by the NAS or hypervisor, declare it (centralisee: true).")),
 "none_workstation": (("Aucune sauvegarde locale détectée sur ce poste","Geen lokale back-up gevonden op deze werkpost","No local backup found on this workstation"),
  ("Rien ne sauvegarde ce poste ; c'est acceptable seulement si aucune donnée n'y reste (dossiers redirigés, OneDrive, serveur).","Niets maakt een back-up van deze werkpost; dat is alleen aanvaardbaar als er geen gegevens op blijven (omgeleide mappen, OneDrive, server).","Nothing backs this workstation up; acceptable only if no data stays on it (redirected folders, OneDrive, server)."),
  ("Vérifier où se trouvent les données de l'utilisateur ; sinon, déplacer les dossiers connus vers OneDrive ou installer un agent de sauvegarde.","Controleer waar de gegevens van de gebruiker staan; verplaats anders de bekende mappen naar OneDrive of installeer een back-upagent.","Check where the user's data lives; otherwise move known folders to OneDrive or install a backup agent.")),
 "centralised": (("Sauvegarde déclarée centralisée","Back-up verklaard als gecentraliseerd","Backup declared as centralised"),
  ("Le technicien déclare que cette machine est sauvegardée ailleurs (NAS, hyperviseur, service cloud) : Étai ne peut pas le vérifier depuis la machine.","De technicus verklaart dat deze machine elders wordt geback-upt (NAS, hypervisor, cloudservice): Étai kan dit niet vanaf de machine controleren.","The technician declares this machine is backed up elsewhere (NAS, hypervisor, cloud service): Étai cannot verify it from the machine."),
  ("Joindre au dossier une capture ou un rapport de la solution centrale (dernier succès, rétention).","Voeg een schermafbeelding of rapport van de centrale oplossing toe aan het dossier (laatste succes, bewaartermijn).","Attach a screenshot or report from the central solution (last success, retention) to the file.")),
 "status_unknown": (("Logiciel de sauvegarde dont l'issue des travaux n'est pas lisible","Back-upsoftware waarvan het resultaat van taken niet leesbaar is","Backup software whose job outcome cannot be read"),
  ("Étai détecte ce logiciel mais ne sait pas encore lire ses résultats : la réussite des sauvegardes reste à vérifier.","Étai detecteert deze software maar kan de resultaten nog niet lezen: het slagen van de back-ups moet nog gecontroleerd worden.","Étai detects this software but cannot read its results yet: backup success remains to be checked."),
  ("Contrôler le dernier succès et les alertes dans la console du logiciel, et le consigner au dossier.","Controleer het laatste succes en de waarschuwingen in de console van de software en noteer het in het dossier.","Check the last success and alerts in the product console, and record it in the file.")),
 "job.none": (("Aucun travail de sauvegarde dans les journaux depuis %d jours","Geen back-uptaak in de logboeken sinds %d dagen","No backup job in the event logs for %d days"),
  ("Le logiciel est installé mais aucun travail n'a été journalisé : il n'est peut-être pas configuré ou planifié.","De software is geïnstalleerd maar er is geen taak gelogd: ze is misschien niet geconfigureerd of gepland.","The software is installed but no job was logged: it may not be configured or scheduled."),
  ("Vérifier la planification et la destination des travaux.","Controleer de planning en de bestemming van de taken.","Check the job schedule and destination.")),
 "job.never": (("Aucune sauvegarde réussie depuis %d jours","Geen geslaagde back-up sinds %d dagen","No successful backup for %d days"),
  ("Des travaux tournent mais aucun n'a réussi dans la période lue.","Er lopen taken, maar geen enkele is geslaagd in de gelezen periode.","Jobs run but none succeeded in the period read."),
  ("Analyser l'erreur des derniers travaux (espace, identifiants de la destination, VSS) et relancer une sauvegarde complète.","Analyseer de fout van de laatste taken (ruimte, aanmeldgegevens van de bestemming, VSS) en start een volledige back-up.","Analyse the error of the latest jobs (space, destination credentials, VSS) and run a full backup.")),
 "job.stale": (("Dernière sauvegarde réussie il y a %d jour(s) (%s)","Laatste geslaagde back-up %d dag(en) geleden (%s)","Last successful backup %d day(s) ago (%s)"),
  ("Au-delà de 48 heures sans succès, une panne fait perdre plusieurs jours de travail.","Na meer dan 48 uur zonder succes kost een defect meerdere dagen werk.","Beyond 48 hours without success, a failure loses several days of work."),
  ("Vérifier que la planification est active et que la destination est joignable.","Controleer of de planning actief is en de bestemming bereikbaar.","Check that the schedule is active and the destination reachable.")),
 "job.failing": (("%d échec(s) depuis la dernière sauvegarde réussie","%d mislukking(en) sinds de laatste geslaagde back-up","%d failure(s) since the last successful backup"),
  ("Les derniers travaux échouent : la sauvegarde n'est plus à jour.","De laatste taken mislukken: de back-up is niet meer actueel.","The latest jobs fail: the backup is no longer current."),
  ("Lire l'erreur du dernier échec (colonne Détail) et corriger avant la prochaine planification.","Lees de fout van de laatste mislukking (kolom Detail) en corrigeer vóór de volgende planning.","Read the last failure's error (Detail column) and fix it before the next scheduled run.")),
 "job.failed_recovered": (("%d échec(s) en %d jours, suivis d'un succès","%d mislukking(en) in %d dagen, gevolgd door een succes","%d failure(s) in %d days, followed by a success"),
  ("La sauvegarde a repris, mais des échecs répétés annoncent souvent une destination saturée ou instable.","De back-up werkt weer, maar herhaalde mislukkingen wijzen vaak op een volle of instabiele bestemming.","The backup recovered, but repeated failures often point to a full or unstable destination."),
  ("Surveiller les prochains travaux et l'espace libre de la destination.","Volg de volgende taken en de vrije ruimte van de bestemming op.","Monitor the next jobs and the destination's free space.")),
 "job.warnings": (("%d travail/travaux avec avertissement en %d jours","%d taak/taken met waarschuwing in %d dagen","%d job(s) with warnings in %d days"),
  ("Une sauvegarde « réussie avec avertissement » peut omettre des fichiers ou une machine virtuelle.","Een back-up « geslaagd met waarschuwing » kan bestanden of een virtuele machine overslaan.","A backup that \"succeeded with warnings\" may skip files or a virtual machine."),
  ("Lire les avertissements dans la console du logiciel.","Lees de waarschuwingen in de console van de software.","Read the warnings in the product console.")),
 "vss.none": (("Volumes de données sans cliché instantané","Datavolumes zonder schaduwkopie","Data volumes without shadow copies"),
  ("Sans « versions précédentes », chaque fichier effacé ou écrasé par erreur impose une restauration depuis la sauvegarde.","Zonder « vorige versies » vereist elk per vergissing verwijderd of overschreven bestand een herstel uit de back-up.","Without \"previous versions\", every file deleted or overwritten by mistake requires a restore from backup."),
  ("Activer les clichés instantanés planifiés sur les volumes de partage (Propriétés du volume > Clichés instantanés), en complément de la sauvegarde.","Schakel geplande schaduwkopieën in op de gedeelde volumes (Eigenschappen van het volume > Schaduwkopieën), als aanvulling op de back-up.","Enable scheduled shadow copies on share volumes (Volume properties > Shadow Copies), in addition to backups.")),
 "vss.old": (("Clichés instantanés de plus de %d jours","Schaduwkopieën ouder dan %d dagen","Shadow copies older than %d days"),
  ("Le cliché le plus récent est ancien : la planification des clichés ne tourne plus.","De meest recente schaduwkopie is oud: de planning ervan loopt niet meer.","The newest shadow copy is old: shadow copy scheduling no longer runs."),
  ("Vérifier la tâche planifiée des clichés et l'espace réservé (vssadmin list shadowstorage).","Controleer de geplande taak van de schaduwkopieën en de gereserveerde ruimte (vssadmin list shadowstorage).","Check the shadow copy scheduled task and reserved space (vssadmin list shadowstorage).")),
 "decl.missing": (("Stratégie de sauvegarde non déclarée","Back-upstrategie niet verklaard","Backup strategy not declared"),
  ("Le nombre de copies, la copie hors ligne et le dernier test de restauration ne se lisent pas sur la machine.","Het aantal kopieën, de offline kopie en de laatste hersteltest zijn niet af te lezen op de machine.","Copy count, offline copy and last restore test cannot be read on the machine."),
  ("Remplir la déclaration avec le client (etai declaration > declaration.yaml) et relancer avec --declaration.","Vul de verklaring in met de klant (etai declaration > declaration.yaml) en start opnieuw met --declaration.","Fill in the declaration with the customer (etai declaration > declaration.yaml) and run again with --declaration.")),
 "decl.copies": (("Seulement %d copie(s) des données (règle 3-2-1 : 3)","Slechts %d kopie(ën) van de gegevens (3-2-1-regel: 3)","Only %d copy(ies) of the data (3-2-1 rule: 3)"),
  ("Avec moins de trois copies, une seule panne supplémentaire pendant la restauration fait tout perdre.","Met minder dan drie kopieën doet één extra defect tijdens het herstel alles verliezen.","With fewer than three copies, one more failure during a restore loses everything."),
  ("Ajouter une copie (NAS secondaire, cloud, disque externe en rotation).","Voeg een kopie toe (tweede NAS, cloud, externe schijf in rotatie).","Add a copy (second NAS, cloud, rotated external disk).")),
 "decl.supports": (("Toutes les copies sur un seul type de support","Alle kopieën op één soort medium","All copies on a single media type"),
  ("Un même défaut (firmware de NAS, chiffrement par rançongiciel du partage) peut toucher toutes les copies.","Eenzelfde defect (NAS-firmware, versleuteling van de share door ransomware) kan alle kopieën treffen.","A single defect (NAS firmware, ransomware encrypting the share) can hit every copy."),
  ("Diversifier les supports (NAS + cloud, ou NAS + disque déconnecté).","Varieer de media (NAS + cloud, of NAS + losgekoppelde schijf).","Diversify media (NAS + cloud, or NAS + disconnected disk).")),
 "decl.offsite": (("Aucune copie hors site","Geen kopie buiten de site","No off-site copy"),
  ("Un incendie, un dégât des eaux ou un vol emporte la production et les sauvegardes.","Een brand, waterschade of diefstal neemt productie en back-ups mee.","A fire, water damage or theft takes production and backups together."),
  ("Externaliser une copie (cloud chiffré, disque en rotation conservé ailleurs).","Breng een kopie buiten de site (versleutelde cloud, roterende schijf elders bewaard).","Keep a copy off-site (encrypted cloud, rotated disk stored elsewhere).")),
 "decl.offline": (("Aucune copie hors ligne ni immuable","Geen offline of onveranderlijke kopie","No offline or immutable copy"),
  ("Un rançongiciel qui obtient les droits d'administration chiffre aussi les sauvegardes joignables en ligne.","Ransomware met beheerdersrechten versleutelt ook de online bereikbare back-ups.","Ransomware that gains administrative rights also encrypts backups reachable online."),
  ("Prévoir une copie immuable (dépôt renforcé Veeam, instantanés immuables du NAS, stockage objet verrouillé) ou déconnectée.","Voorzie een onveranderlijke kopie (Veeam hardened repository, onveranderlijke NAS-snapshots, vergrendelde objectopslag) of een losgekoppelde.","Provide an immutable copy (Veeam hardened repository, immutable NAS snapshots, locked object storage) or a disconnected one.")),
 "decl.restore_unknown": (("Aucun test de restauration documenté","Geen gedocumenteerde hersteltest","No documented restore test"),
  ("Une sauvegarde jamais restaurée n'est qu'une hypothèse.","Een back-up die nooit werd teruggezet is slechts een veronderstelling.","A backup never restored is only an assumption."),
  ("Restaurer un échantillon (fichiers, et une machine complète au moins une fois par an) et noter la date.","Zet een steekproef terug (bestanden, en minstens één keer per jaar een volledige machine) en noteer de datum.","Restore a sample (files, and a full machine at least once a year) and record the date.")),
 "decl.restore_old": (("Dernier test de restauration ancien (%s)","Laatste hersteltest is oud (%s)","Last restore test is old (%s)"),
  ("Plus d'un an sans test : les changements d'infrastructure ont pu rendre la restauration impossible.","Meer dan een jaar zonder test: wijzigingen in de infrastructuur kunnen het herstel onmogelijk hebben gemaakt.","Over a year without a test: infrastructure changes may have made restoring impossible."),
  ("Planifier un test de restauration et le documenter.","Plan een hersteltest en documenteer die.","Schedule a restore test and document it.")),
}
for code,(f,d,r) in F.items():
  k("f."+code,*f); k("d."+code,*d); k("r."+code,*r)
out = os.path.join(os.path.dirname(__file__), "..", "internal", "loc", "locales")
for i,lang in enumerate(["fr","nl","en"]):
  with open(os.path.join(out, lang+".json"), "w", encoding="utf-8") as fh:
    json.dump({key: v[i] for key,v in sorted(K.items())}, fh, ensure_ascii=False, indent=1); fh.write("\n")
print(len(K), "clés")
