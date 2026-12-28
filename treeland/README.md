# Support Wayland / Treeland

Le backend Wayland de l'application est dans `cmd/catcursor/wayland_linux.go`.
Il dessine l'animal sur une surface `zwlr_layer_shell_v1` transparente aux
clics, en couche `overlay`, une par écran.

Wayland n'expose pas la position globale du pointeur. Le backend lit donc la
position et les boutons par un petit protocole Treeland :
`treeland_cursor_position_v1`. Ce dossier contient tout ce qu'il faut pour
l'ajouter à Treeland.

## Contenu

- `protocols/treeland-cursor-position-unstable-v1.xml` : description du
  protocole.
- `treeland-protocols/xml/` : copie du XML, prête pour le dépôt
  `treeland-protocols` (à proposer en amont).
- `0001-Add-treeland-cursor-position-protocol.patch` : patch Treeland
  (0.11.0, `git` HEAD `4fdc564e8ade2cefdf63a39126ed79562d5f670b`).
  Il ajoute :
  - le module serveur `src/modules/cursor-position/` ;
  - le signal `WCursor::buttonsChanged` dans waylib ;
  - l'attachement du global dans `WaylandServer::installRuntimeProtocols()`.
- `src/` et `waylib/` : les mêmes fichiers que dans le patch, pour lecture.

## Protocole

Global `treeland_cursor_position_v1`, version 1.

- Requête `destroy`.
- Événement `position(fixed x, fixed y)` : position du pointeur en
  coordonnées logiques globales.
- Événement `buttons(uint state)` : bit 0 = gauche, bit 1 = droite,
  bit 2 = milieu.

À chaque `bind`, le serveur envoie la position et l'état des boutons
courants, puis un événement à chaque changement. Le client ne reçoit ni
focus clavier, ni événements d'entrée ; il doit poser une région d'entrée
vide pour laisser passer les clics.

## Appliquer le patch et reconstruire Treeland

```sh
git clone https://github.com/linuxdeepin/treeland.git
cd treeland
git checkout 4fdc564e8ade2cefdf63a39126ed79562d5f670b
git apply --check /chemin/vers/0001-Add-treeland-cursor-position-protocol.patch
git apply /chemin/vers/0001-Add-treeland-cursor-position-protocol.patch
```

Compiler Treeland et waylib avec les dépendances de développement habituelles
(Qt 6, wayland-server, treeland-protocols, waylib), puis installer le paquet
et redémarrer la session. Le détail de la compilation est celui du dépôt
Treeland (`README.md`, `debian/rules` ou `CMakePresets.json`).

Pour proposer en amont : envoyer le XML au dépôt `treeland-protocols`, puis le
patch Treeland sur `linuxdeepin/treeland` (et le signal `buttonsChanged` sur
waylib s'il est séparé).

## État de vérification

- L'application Go compile et un test avec un faux serveur Wayland vérifie le
  handshake, la création de la surface layer, la région d'entrée vide, le
  déplacement du pointeur, les boutons, les pixels `wl_shm` et la
  fermeture (`go test ./cmd/catcursor -run TestWaylandOverlayProtocol`).
- Le patch Treeland n'a **pas** été compilé ici : les en-têtes de
  développement Qt 6 / wayland-server / waylib ne sont pas installés sur cette
  machine.
- Aucun essai sur une vraie session Treeland n'a été fait (la session
  actuelle est X11).

## Limites connues

- L'échelle est fixée à 1 : les coordonnées logiques de `xdg-output` sont
  utilisées telles quelles. Sur un écran HiDPI, l'animal peut être plus petit
  que prévu ; il faudra gérer `wl_surface.set_buffer_scale` et la taille en
  pixels physiques.
- Le protocole est `unstable-v1` : son nom peut changer avant l'acceptation
  en amont.
- Si Treeland n'a pas le protocole, l'application s'arrête avec un message
  qui renvoie vers ce dossier.
