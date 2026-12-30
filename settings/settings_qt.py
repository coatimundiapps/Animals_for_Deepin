"""settings_qt.py — Settings window for Animals cursor for Deepin (Qt 6).

The window follows the Deepin 25 "chameleon" style through dde-qt6integration.
Preferences are shared with the Go application in
cat-cursor-desktop/preferences.json: every change is written at once and the
window reads the file again when the tray menu changes it. The language
choice is part of those preferences and is used by the tray menu too.

The live preview is drawn by the Go application: this window sends the
pointer position in preview-req.json and shows the frames it receives
(meta.json + frame.rgba) in the user runtime directory.
"""
from __future__ import annotations

import argparse
import json
import os
import re
import sys
import time
from pathlib import Path
from typing import Optional

try:
    from PyQt6.QtCore import (
        QPoint, QPropertyAnimation, QRect, QRectF, QSize, Qt, QTimer, pyqtProperty,
    )
    from PyQt6.QtGui import (
        QColor, QFont, QIcon, QImage, QKeySequence, QPainter, QPalette, QPen, QPixmap,
    )
    from PyQt6.QtWidgets import (
        QAbstractButton, QApplication, QComboBox, QDialog, QFileDialog, QFrame,
        QGridLayout, QGroupBox, QHBoxLayout, QKeySequenceEdit, QLabel, QMessageBox,
        QPushButton, QSizePolicy, QSlider, QTabWidget, QToolButton, QVBoxLayout, QWidget,
    )
except ImportError:
    sys.exit("PyQt6 is missing. Install it with: sudo apt install python3-pyqt6")

APP_NAME = "Animals cursor for Deepin"
APP_VERSION = "1.2.0"
APP_ID = "animals-cursor"
UPSTREAM_URL = "https://github.com/danielc852/cat-cursor"
SOURCE_URL = "https://github.com/coatimundiapps/Animals_for_Deepin"
SCRIPT_DIR = Path(__file__).resolve().parent

LANGS = [
    ("", "Auto (system)"),
    ("en", "English"), ("de", "Deutsch"), ("es", "Español"), ("fr", "Français"),
    ("ja", "日本語"), ("pt", "Português"), ("th", "ไทย"), ("zh", "中文"),
]
PROFILE_SLOTS = ("desktop", "work", "night")
LANG_CODES = [code for code, _ in LANGS]

DEFAULT_COAT = 0  # Coati
DEFAULTS = {
    "Coat": DEFAULT_COAT, "Size": 56, "Gap": 8, "Speed": 64,
    "NoSleep": False, "Still": False, "Toys": True, "ToyDelay": 10,
    "NapDelay": 7, "Sounds": False, "Volume": 60, "Scroll": True,
    "ScrollSteps": 1, "HidePointer": False, "FreeRoam": False, "RoamSize": 56,
    "SecondCoat": -1, "Screen": -1, "RoamZone": "",
    "HideFullscreen": True, "PresentMode": True,
    "Autostart": True, "Theme": "", "Language": "",
    "Curious": False, "RoamWalk": 8, "CoatTheme": "", "Seasonal": False,
    "PointerMark": "", "PointerMarkSize": 12, "PointerMarkColor": "#ff4d8d",
    "ShortcutEnabled": True, "Shortcut": "Ctrl+Alt+Shift+C", "HideTyping": False,
}

SHORTCUT_DEFAULT = "Ctrl+Alt+Shift+C"
MARKER_COLORS = ["#ff4d8d", "#ffd166", "#4dd0e1", "#ffffff", "#111111"]


def valid_shortcut(text: str) -> bool:
    text = text.strip()
    if not text:
        return True
    parts = text.split("+")
    if len(parts) < 2:
        return False
    mods = [p.strip().lower() for p in parts[:-1]]
    if any(m not in ("ctrl", "control", "alt", "option", "shift", "meta", "super", "win", "logo") for m in mods):
        return False
    if not any(m in ("ctrl", "control", "alt", "option", "meta", "super", "win", "logo") for m in mods):
        return False
    key = parts[-1].strip().upper()
    special = {"SPACE", "TAB", "RETURN", "ENTER", "ESC", "ESCAPE", "BACKSPACE", "DELETE", "DEL",
               "HOME", "END", "PAGEUP", "PGUP", "PAGEDOWN", "PGDN", "UP", "DOWN", "LEFT",
               "RIGHT", "INSERT"}
    if key in special:
        return True
    if len(key) == 1 and (key.isascii() and (key.isalpha() or key.isdigit())):
        return True
    if re.fullmatch(r"F([1-9]|1[0-9]|2[0-4])", key):
        return True
    return False

# Animal names in list order (Coati and Deepin first, then the zoo animals).
ANIMALS = {
    "en": [
        "Coati", "Deepin", "Black cat", "Orange tabby", "Dog", "Fox", "Rabbit",
        "Bear", "Panda", "Koala", "Tiger", "Lion", "Monkey", "Raccoon",
        "Red panda", "Squirrel", "Mouse", "Hamster", "Hedgehog", "Pig", "Cow",
        "Sheep", "Deer", "Giraffe", "Zebra", "Elephant", "Capybara", "Axolotl",
        "Penguin", "Duck", "Chicken", "Owl", "Frog", "Turtle",
    ],
    "de": [
        "Coati", "Deepin", "Schwarze Katze", "Orangefarbene Katze", "Hund",
        "Fuchs", "Hase", "Bär", "Panda", "Koala", "Tiger", "Löwe", "Affe",
        "Waschbär", "Roter Panda", "Eichhörnchen", "Maus", "Hamster", "Igel",
        "Schwein", "Kuh", "Schaf", "Reh", "Giraffe", "Zebra", "Elefant",
        "Capybara", "Axolotl", "Pinguin", "Ente", "Huhn", "Eule", "Frosch",
        "Schildkröte",
    ],
    "es": [
        "Coati", "Deepin", "Gato negro", "Gato naranja", "Perro", "Zorro",
        "Conejo", "Oso", "Panda", "Koala", "Tigre", "León", "Mono", "Mapache",
        "Panda rojo", "Ardilla", "Ratón", "Hámster", "Erizo", "Cerdo", "Vaca",
        "Oveja", "Ciervo", "Jirafa", "Cebra", "Elefante", "Capibara", "Ajolote",
        "Pingüino", "Pato", "Gallina", "Búho", "Rana", "Tortuga",
    ],
    "fr": [
        "Coati", "Deepin", "Chat noir", "Chat roux", "Chien", "Renard",
        "Lapin", "Ours", "Panda", "Koala", "Tigre", "Lion", "Singe",
        "Raton laveur", "Panda roux", "Écureuil", "Souris", "Hamster",
        "Hérisson", "Cochon", "Vache", "Mouton", "Cerf", "Girafe", "Zèbre",
        "Éléphant", "Capybara", "Axolotl", "Pingouin", "Canard", "Poule",
        "Chouette", "Grenouille", "Tortue",
    ],
    "ja": [
        "コアティ", "ディーピン", "黒猫", "茶トラ", "犬", "キツネ", "ウサギ",
        "クマ", "パンダ", "コアラ", "トラ", "ライオン", "サル", "アライグマ",
        "レッサーパンダ", "リス", "ネズミ", "ハムスター", "ハリネズミ", "ブタ",
        "ウシ", "ヒツジ", "シカ", "キリン", "シマウマ", "ゾウ", "カピバラ",
        "ウーパールーパー", "ペンギン", "アヒル", "ニワトリ", "フクロウ",
        "カエル", "カメ",
    ],
    "pt": [
        "Coati", "Deepin", "Gato preto", "Gato laranja", "Cão", "Raposa",
        "Coelho", "Urso", "Panda", "Coala", "Tigre", "Leão", "Macaco",
        "Guaxinim", "Panda-vermelho", "Esquilo", "Rato", "Hamster", "Ouriço",
        "Porco", "Vaca", "Ovelha", "Veado", "Girafa", "Zebra", "Elefante",
        "Capivara", "Axolote", "Pinguim", "Pato", "Galinha", "Coruja", "Rã",
        "Tartaruga",
    ],
    "th": [
        "โคอาติ", "ดีพิน", "แมวดำ", "แมวส้ม", "หมา", "จิ้งจอก", "กระต่าย",
        "หมี", "แพนด้า", "หมีโคอาลา", "เสือ", "สิงโต", "ลิง", "แรคคูน",
        "แพนด้าแดง", "กระรอก", "หนู", "แฮมสเตอร์", "เม่น", "หมู", "วัว", "แกะ",
        "กวาง", "ยีราฟ", "ม้าลาย", "ช้าง", "คาปิบารา", "แอกโซลอเติล", "เพนกวิน",
        "เป็ด", "ไก่", "นกฮูก", "กบ", "เต่า",
    ],
    "zh": [
        "长鼻浣熊", "Deepin 浣熊", "黑猫", "橘猫", "狗", "狐狸", "兔子", "熊",
        "熊猫", "考拉", "老虎", "狮子", "猴子", "浣熊", "小熊猫", "松鼠", "老鼠",
        "仓鼠", "刺猬", "猪", "奶牛", "绵羊", "鹿", "长颈鹿", "斑马", "大象",
        "水豚", "美西螈", "企鹅", "鸭子", "鸡", "猫头鹰", "青蛙", "乌龟",
    ],
}
NAMES = ANIMALS["en"]

TEXTS = {
    "en": {
        "settings": "Settings",
        "subtitle": "Animals follow your pointer on the Deepin desktop",
        "preview_title": "Preview",
        "preview_hint": "Move the pointer inside the preview and click or drag.",
        "behaviour_title": "Behaviour",
        "sleep_title": "Sleep when idle",
        "sleep_sub": "The companion naps after a rest without movement.",
        "still_title": "Reduce motion",
        "still_sub": "Keep the animal still while it follows the pointer.",
        "toys_title": "Play when idle",
        "toys_sub": "A toy appears after a rest without pointer movement.",
        "sounds_title": "Quiet sounds",
        "sounds_sub": "Soft tones on click, toys, purring and sleep.",
        "scroll_title": "Roll on scroll",
        "scroll_sub": "Rolls when you use the mouse wheel or two-finger scroll.",
        "hide_pointer_title": "Hide system pointer",
        "hide_pointer_sub": "Hides the arrow on X11 while the animal is visible.",
        "animal_title": "Animal",
        "choose_animal": "Choose a companion",
        "tracking_title": "Tracking",
        "size": "Size",
        "gap": "Pointer gap",
        "speed": "Max follow speed",
        "language": "Language",
        "language_tip": "Language of the settings window and the tray menu",
        "reset": "Reset to Defaults",
        "reset_tip": "Restore every setting to its factory default",
        "about": "About",
        "about_tip": "About Animals cursor for Deepin",
        "close": "Close",
        "about_title": "About Animals cursor for Deepin",
        "about_desc": "A click-through companion that follows your pointer on the Deepin desktop. Choose the Coati, the Deepin raccoon or one of 32 other animals.",
        "about_based_pre": "Based on",
        "about_based_post": "by danielc852, adapted for Deepin.",
        "about_link": "Cat Cursor",
        "about_source": "Source code:",
        "companion_tab": "Companion",
        "auto_language": "Auto (system)",
        "toy_delay": "Toy delay",
        "nap_delay": "Sleep delay",
        "wheel_steps": "Wheel sensitivity",
        "wheel_steps_hint": "Steps needed for one roll (1 = one step).",
        "volume": "Sound volume",
        "test_sound": "Test sound",
        "test_sound_tip": "Play the short tones. The companion must be running.",
        "roam_title": "Roam freely",
        "roam_size": "Roam size",
        "roam_sub": "Walk around alone without following the pointer.",
        "fullscreen_title": "Hide in fullscreen",
        "fullscreen_sub": "Hide during videos, games and presentations.",
        "autostart_title": "Start at login",
        "autostart_sub": "Launch the companion when you sign in.",
        "system_title": "System",
        "adjust_title": "Timing and sound",
        "second_title": "Second animal",
        "none": "None",
        "screen_title": "Screen",
        "screen_auto": "Automatic",
        "screen_n": "Screen %d",
        "theme_title": "Theme",
        "theme_auto": "Auto (system)",
        "theme_light": "Light",
        "theme_dark": "Dark",
        "profiles_title": "Profiles",
        "profile_desktop": "Desktop",
        "profile_work": "Work",
        "profile_night": "Night",
        "profile_apply": "Apply",
        "profile_save": "Save",
        "profile_delete": "Delete",
        "curious_title": "Curious mode",
        "curious_sub": "Stay close to the pointer and keep looking at it.",
        "seasonal_title": "Seasonal accessories",
        "seasonal_sub": "A small hat in winter and a leaf in autumn.",
        "roam_walk": "Walk pause",
        "coat_theme_title": "Coat colours",
        "coat_theme_none": "Original",
        "coat_theme_warm": "Warm",
        "coat_theme_cool": "Cool",
        "coat_theme_pastel": "Pastel",
        "coat_theme_mono": "Monochrome",
        "backup_title": "Settings file",
        "export": "Export settings…",
        "import": "Import settings…",
        "export_dialog": "Export settings",
        "import_dialog": "Import settings",
        "export_done": "Settings exported.",
        "export_failed": "Could not export this file.",
        "import_done": "Settings imported.",
        "import_failed": "Could not import this file.",
        "autostart_on": "Start at login enabled",
        "autostart_off": "Start at login disabled",
        "roam_zone_title": "Roam area",
        "roam_zone_whole": "Whole screen",
        "roam_zone_left": "Left half",
        "roam_zone_right": "Right half",
        "roam_zone_top": "Top half",
        "roam_zone_bottom": "Bottom half",
        "roam_zone_center": "Center",
        "screen_tip": "Used at start and to limit free roam to this screen.",
        "present_title": "Presentation mode",
        "present_sub": "Pause during meetings and screen sharing, then resume automatically.",
        "roam_zone_tip": "Limit free roam to this part of the screen.",
        "marker_title": "Pointer and shortcut",
        "marker_style": "Marker style",
        "marker_auto": "Automatic (when pointer is hidden)",
        "marker_off": "Off",
        "marker_dot": "Dot",
        "marker_ring": "Ring",
        "marker_paw": "Paw",
        "marker_size": "Marker size",
        "marker_color": "Marker colour",
        "color_pink": "Pink",
        "color_yellow": "Yellow",
        "color_cyan": "Cyan",
        "color_white": "White",
        "color_black": "Black",
        "shortcut_title": "Global shortcut",
        "shortcut_enable_title": "Enable show/hide shortcut",
        "shortcut_enable_sub": "Press the shortcut to pause or resume the companion.",
        "shortcut_tip": "Use Ctrl, Alt or Meta with another key.",
        "shortcut_invalid": "Choose a key with Ctrl, Alt or Meta.",
        "typing_title": "Hide while typing",
        "typing_sub": "Hide the companion while keys are pressed, without resetting its position.",
    },
    "de": {
        "settings": "Einstellungen",
        "subtitle": "Tiere folgen deinem Zeiger auf dem Deepin-Desktop",
        "preview_title": "Vorschau",
        "preview_hint": "Bewege den Zeiger in die Vorschau und klicke oder ziehe.",
        "behaviour_title": "Verhalten",
        "sleep_title": "Bei Inaktivität schlafen",
        "sleep_sub": "Der Begleiter schläft nach einer Ruhephase ohne Bewegung.",
        "still_title": "Bewegung reduzieren",
        "still_sub": "Das Tier bleibt still, während es dem Zeiger folgt.",
        "toys_title": "Spielen bei Ruhe",
        "toys_sub": "Nach einer Ruhephase ohne Zeigerbewegung erscheint ein Spielzeug.",
        "sounds_title": "Leise Töne",
        "sounds_sub": "Sanfte Töne bei Klick, Spielzeug, Schnurren und Schlaf.",
        "scroll_title": "Rollen beim Scrollen",
        "scroll_sub": "Rollt beim Mausrad oder beim Scrollen mit zwei Fingern.",
        "hide_pointer_title": "Systemzeiger ausblenden",
        "hide_pointer_sub": "Blendet den Pfeil unter X11 aus, solange das Tier sichtbar ist.",
        "animal_title": "Tier",
        "choose_animal": "Begleiter wählen",
        "tracking_title": "Verfolgung",
        "size": "Größe",
        "gap": "Zeigerabstand",
        "speed": "Max. Folgetempo",
        "language": "Sprache",
        "language_tip": "Sprache der Einstellungen und des Tray-Menüs",
        "reset": "Standard wiederherstellen",
        "reset_tip": "Alle Einstellungen auf die Werkseinstellungen zurücksetzen",
        "about": "Über",
        "about_tip": "Über Animals cursor for Deepin",
        "close": "Schließen",
        "about_title": "Über Animals cursor for Deepin",
        "about_desc": "Ein klickdurchlässiger Begleiter, der deinem Zeiger auf dem Deepin-Desktop folgt. Wähle den Coati, den Deepin-Waschbär oder eines von 32 weiteren Tieren.",
        "about_based_pre": "Basiert auf",
        "about_based_post": "von danielc852, angepasst für Deepin.",
        "about_link": "Cat Cursor",
        "about_source": "Quellcode:",
        "companion_tab": "Begleiter",
        "auto_language": "Automatisch (System)",
        "toy_delay": "Spielzeug-Verzögerung",
        "nap_delay": "Verzögerung Schlaf",
        "wheel_steps": "Mausrad-Empfindlichkeit",
        "wheel_steps_hint": "Schritte für eine Rolle (1 = ein Schritt).",
        "volume": "Lautstärke",
        "test_sound": "Ton testen",
        "test_sound_tip": "Die kurzen Töne abspielen. Der Begleiter muss laufen.",
        "roam_title": "Frei umherstreifen",
        "roam_size": "Größe beim Umherstreifen",
        "roam_sub": "Allein herumlaufen, ohne dem Zeiger zu folgen.",
        "fullscreen_title": "Im Vollbild ausblenden",
        "fullscreen_sub": "Bei Videos, Spielen und Präsentationen ausblenden.",
        "autostart_title": "Beim Anmelden starten",
        "autostart_sub": "Begleiter bei der Anmeldung starten.",
        "system_title": "System",
        "adjust_title": "Zeit und Ton",
        "second_title": "Zweites Tier",
        "none": "Keines",
        "screen_title": "Bildschirm",
        "screen_auto": "Automatisch",
        "screen_n": "Bildschirm %d",
        "theme_title": "Design",
        "theme_auto": "Automatisch (System)",
        "theme_light": "Hell",
        "theme_dark": "Dunkel",
        "profiles_title": "Profile",
        "profile_desktop": "Desktop",
        "profile_work": "Arbeit",
        "profile_night": "Nacht",
        "profile_apply": "Anwenden",
        "profile_save": "Speichern",
        "profile_delete": "Löschen",
        "curious_title": "Neugieriger Modus",
        "curious_sub": "Nah am Zeiger bleiben und ihn ansehen.",
        "seasonal_title": "Saisonzubehör",
        "seasonal_sub": "Im Winter ein kleiner Hut, im Herbst ein Blatt.",
        "roam_walk": "Gehpause",
        "coat_theme_title": "Fellfarben",
        "coat_theme_none": "Original",
        "coat_theme_warm": "Warm",
        "coat_theme_cool": "Kühl",
        "coat_theme_pastel": "Pastell",
        "coat_theme_mono": "Einfarbig",
        "backup_title": "Einstellungsdatei",
        "export": "Einstellungen exportieren…",
        "import": "Einstellungen importieren…",
        "export_dialog": "Einstellungen exportieren",
        "import_dialog": "Einstellungen importieren",
        "export_done": "Einstellungen exportiert.",
        "export_failed": "Diese Datei konnte nicht exportiert werden.",
        "import_done": "Einstellungen importiert.",
        "import_failed": "Diese Datei konnte nicht importiert werden.",
        "autostart_on": "Anmelden automatisch aktiviert",
        "autostart_off": "Anmelden automatisch deaktiviert",
        "roam_zone_title": "Bewegungsbereich",
        "roam_zone_whole": "Ganzer Bildschirm",
        "roam_zone_left": "Linke Hälfte",
        "roam_zone_right": "Rechte Hälfte",
        "roam_zone_top": "Obere Hälfte",
        "roam_zone_bottom": "Untere Hälfte",
        "roam_zone_center": "Mitte",
        "screen_tip": "Wird beim Start und zur Begrenzung des freien Umherstreifens auf diesen Bildschirm verwendet.",
        "present_title": "Präsentationsmodus",
        "present_sub": "Pausiert in Besprechungen und bei Bildschirmfreigabe und läuft danach automatisch weiter.",
        "roam_zone_tip": "Begrenzt das freie Umherstreifen auf diesen Teil des Bildschirms.",
        "marker_title": "Zeiger und Kürzel",
        "marker_style": "Markierungsstil",
        "marker_auto": "Automatisch (wenn Zeiger ausgeblendet)",
        "marker_off": "Aus",
        "marker_dot": "Punkt",
        "marker_ring": "Ring",
        "marker_paw": "Pfote",
        "marker_size": "Markierungsgröße",
        "marker_color": "Markierungsfarbe",
        "color_pink": "Rosa",
        "color_yellow": "Gelb",
        "color_cyan": "Türkis",
        "color_white": "Weiß",
        "color_black": "Schwarz",
        "shortcut_title": "Globales Tastenkürzel",
        "shortcut_enable_title": "Kürzel zum Anzeigen/Ausblenden aktivieren",
        "shortcut_enable_sub": "Mit dem Kürzel pausiert oder startet der Begleiter.",
        "shortcut_tip": "Ctrl, Alt oder Meta mit einer weiteren Taste verwenden.",
        "shortcut_invalid": "Taste mit Ctrl, Alt oder Meta wählen.",
        "typing_title": "Beim Tippen ausblenden",
        "typing_sub": "Blendet den Begleiter beim Tippen aus, ohne seine Position zurückzusetzen.",
    },
    "es": {
        "settings": "Configuración",
        "subtitle": "Los animales siguen tu puntero en el escritorio Deepin",
        "preview_title": "Vista previa",
        "preview_hint": "Mueve el puntero dentro de la vista previa y haz clic o arrastra.",
        "behaviour_title": "Comportamiento",
        "sleep_title": "Dormir en reposo",
        "sleep_sub": "El compañero duerme tras un descanso sin movimiento.",
        "still_title": "Reducir movimiento",
        "still_sub": "Mantiene al animal quieto mientras sigue el puntero.",
        "toys_title": "Jugar en reposo",
        "toys_sub": "Aparece un juguete tras un descanso sin mover el puntero.",
        "sounds_title": "Sonidos suaves",
        "sounds_sub": "Tonos suaves al hacer clic, al aparecer el juguete, al ronronear y al dormir.",
        "scroll_title": "Rodar al desplazar",
        "scroll_sub": "Rueda con la rueda del ratón o el desplazamiento a dos dedos.",
        "hide_pointer_title": "Ocultar puntero del sistema",
        "hide_pointer_sub": "Oculta la flecha en X11 mientras el animal está visible.",
        "animal_title": "Animal",
        "choose_animal": "Elige un compañero",
        "tracking_title": "Seguimiento",
        "size": "Tamaño",
        "gap": "Distancia del puntero",
        "speed": "Velocidad máxima",
        "language": "Idioma",
        "language_tip": "Idioma de la ventana de configuración y del menú de bandeja",
        "reset": "Restablecer valores",
        "reset_tip": "Restaurar todos los ajustes a sus valores de fábrica",
        "about": "Acerca de",
        "about_tip": "Acerca de Animals cursor for Deepin",
        "close": "Cerrar",
        "about_title": "Acerca de Animals cursor for Deepin",
        "about_desc": "Un compañero transparente que sigue tu puntero en el escritorio Deepin. Elige el Coati, el mapache Deepin o uno de los otros 32 animales.",
        "about_based_pre": "Basado en",
        "about_based_post": "de danielc852, adaptado para Deepin.",
        "about_link": "Cat Cursor",
        "about_source": "Código fuente:",
        "companion_tab": "Compañero",
        "auto_language": "Automático (sistema)",
        "toy_delay": "Retardo del juguete",
        "nap_delay": "Retardo de la siesta",
        "wheel_steps": "Sensibilidad de la rueda",
        "wheel_steps_hint": "Pasos para una vuelta (1 = un paso).",
        "volume": "Volumen del sonido",
        "test_sound": "Probar sonido",
        "test_sound_tip": "Reproduce los tonos cortos. El compañero debe estar activo.",
        "roam_title": "Vagar libremente",
        "roam_size": "Tamaño al pasear",
        "roam_sub": "Caminar solo sin seguir el puntero.",
        "fullscreen_title": "Ocultar en pantalla completa",
        "fullscreen_sub": "Ocultarse en vídeos, juegos y presentaciones.",
        "autostart_title": "Iniciar al iniciar sesión",
        "autostart_sub": "Iniciar el compañero al entrar en la sesión.",
        "system_title": "Sistema",
        "adjust_title": "Tiempo y sonido",
        "second_title": "Segundo animal",
        "none": "Ninguno",
        "screen_title": "Pantalla",
        "screen_auto": "Automática",
        "screen_n": "Pantalla %d",
        "theme_title": "Tema",
        "theme_auto": "Automático (sistema)",
        "theme_light": "Claro",
        "theme_dark": "Oscuro",
        "profiles_title": "Perfiles",
        "profile_desktop": "Escritorio",
        "profile_work": "Trabajo",
        "profile_night": "Noche",
        "profile_apply": "Aplicar",
        "profile_save": "Guardar",
        "profile_delete": "Eliminar",
        "curious_title": "Modo curioso",
        "curious_sub": "Mantente cerca del puntero y míralo.",
        "seasonal_title": "Accesorios de temporada",
        "seasonal_sub": "Un pequeño sombrero en invierno y una hoja en otoño.",
        "roam_walk": "Pausa de paseo",
        "coat_theme_title": "Colores del pelaje",
        "coat_theme_none": "Original",
        "coat_theme_warm": "Cálido",
        "coat_theme_cool": "Frío",
        "coat_theme_pastel": "Pastel",
        "coat_theme_mono": "Monocromo",
        "backup_title": "Archivo de ajustes",
        "export": "Exportar ajustes…",
        "import": "Importar ajustes…",
        "export_dialog": "Exportar ajustes",
        "import_dialog": "Importar ajustes",
        "export_done": "Ajustes exportados.",
        "export_failed": "No se pudo exportar este archivo.",
        "import_done": "Ajustes importados.",
        "import_failed": "No se pudo importar este archivo.",
        "autostart_on": "Inicio automático activado",
        "autostart_off": "Inicio automático desactivado",
        "roam_zone_title": "Zona de paseo",
        "roam_zone_whole": "Toda la pantalla",
        "roam_zone_left": "Mitad izquierda",
        "roam_zone_right": "Mitad derecha",
        "roam_zone_top": "Mitad superior",
        "roam_zone_bottom": "Mitad inferior",
        "roam_zone_center": "Centro",
        "screen_tip": "Se usa al inicio y para limitar el paseo libre a esta pantalla.",
        "present_title": "Modo presentación",
        "present_sub": "Pausa durante reuniones y uso compartido de pantalla y se reanuda automáticamente.",
        "roam_zone_tip": "Limita el paseo libre a esta parte de la pantalla.",
        "marker_title": "Puntero y atajo",
        "marker_style": "Estilo del marcador",
        "marker_auto": "Automático (cuando el puntero está oculto)",
        "marker_off": "Desactivado",
        "marker_dot": "Punto",
        "marker_ring": "Anillo",
        "marker_paw": "Huella",
        "marker_size": "Tamaño del marcador",
        "marker_color": "Color del marcador",
        "color_pink": "Rosa",
        "color_yellow": "Amarillo",
        "color_cyan": "Cian",
        "color_white": "Blanco",
        "color_black": "Negro",
        "shortcut_title": "Atajo global",
        "shortcut_enable_title": "Activar atajo para mostrar/ocultar",
        "shortcut_enable_sub": "Pulsa el atajo para pausar o reanudar el compañero.",
        "shortcut_tip": "Usa Ctrl, Alt o Meta con otra tecla.",
        "shortcut_invalid": "Elige una tecla con Ctrl, Alt o Meta.",
        "typing_title": "Ocultar al escribir",
        "typing_sub": "Oculta el compañero al pulsar teclas, sin reiniciar su posición.",
    },
    "fr": {
        "settings": "Réglages",
        "subtitle": "Les animaux suivent votre pointeur sur le bureau Deepin",
        "preview_title": "Aperçu",
        "preview_hint": "Déplacez le pointeur dans l'aperçu et cliquez ou glissez.",
        "behaviour_title": "Comportement",
        "sleep_title": "Dormir au repos",
        "sleep_sub": "Le compagnon s'endort après un repos sans mouvement.",
        "still_title": "Réduire les mouvements",
        "still_sub": "Garde l'animal immobile pendant qu'il suit le pointeur.",
        "toys_title": "Jouer au repos",
        "toys_sub": "Un jouet apparaît après un repos sans mouvement du pointeur.",
        "sounds_title": "Sons discrets",
        "sounds_sub": "Tonalités douces au clic, au jouet, au ronronnement et à la sieste.",
        "scroll_title": "Rouler au défilement",
        "scroll_sub": "Roule avec la molette ou le défilement à deux doigts.",
        "hide_pointer_title": "Masquer le pointeur système",
        "hide_pointer_sub": "Masque la flèche sous X11 quand l'animal est visible.",
        "animal_title": "Animal",
        "choose_animal": "Choisir un compagnon",
        "tracking_title": "Suivi",
        "size": "Taille",
        "gap": "Écart du pointeur",
        "speed": "Vitesse max",
        "language": "Langue",
        "language_tip": "Langue de la fenêtre de réglages et du menu du tray",
        "reset": "Réinitialiser",
        "reset_tip": "Rétablir tous les réglages par défaut",
        "about": "À propos",
        "about_tip": "À propos de Animals cursor for Deepin",
        "close": "Fermer",
        "about_title": "À propos de Animals cursor for Deepin",
        "about_desc": "Un compagnon transparent qui suit votre pointeur sur le bureau Deepin. Choisissez le Coati, le raton laveur Deepin ou l'un des 32 autres animaux.",
        "about_based_pre": "Basé sur",
        "about_based_post": "par danielc852, adapté pour Deepin.",
        "about_link": "Cat Cursor",
        "about_source": "Code source :",
        "companion_tab": "Compagnon",
        "auto_language": "Auto (système)",
        "toy_delay": "Délai du jouet",
        "nap_delay": "Délai de sieste",
        "wheel_steps": "Sensibilité de la molette",
        "wheel_steps_hint": "Crans pour une roulade (1 = un cran).",
        "volume": "Volume des sons",
        "test_sound": "Tester le son",
        "test_sound_tip": "Jouer les sons courts. Le compagnon doit être lancé.",
        "roam_title": "Se promener librement",
        "roam_size": "Taille en promenade",
        "roam_sub": "Se déplacer seul sans suivre le pointeur.",
        "fullscreen_title": "Masquer en plein écran",
        "fullscreen_sub": "Se masquer pendant les vidéos, jeux et présentations.",
        "autostart_title": "Lancer à l'ouverture de session",
        "autostart_sub": "Démarrer le compagnon à la connexion.",
        "system_title": "Système",
        "adjust_title": "Durées et son",
        "second_title": "Deuxième animal",
        "none": "Aucun",
        "screen_title": "Écran",
        "screen_auto": "Automatique",
        "screen_n": "Écran %d",
        "theme_title": "Thème",
        "theme_auto": "Auto (système)",
        "theme_light": "Clair",
        "theme_dark": "Sombre",
        "profiles_title": "Profils",
        "profile_desktop": "Bureau",
        "profile_work": "Travail",
        "profile_night": "Nuit",
        "profile_apply": "Appliquer",
        "profile_save": "Enregistrer",
        "profile_delete": "Supprimer",
        "curious_title": "Mode curieux",
        "curious_sub": "Rester près du pointeur et le regarder.",
        "seasonal_title": "Accessoires saisonniers",
        "seasonal_sub": "Un petit bonnet en hiver et une feuille en automne.",
        "roam_walk": "Pause de promenade",
        "coat_theme_title": "Couleurs du pelage",
        "coat_theme_none": "Original",
        "coat_theme_warm": "Chaud",
        "coat_theme_cool": "Froid",
        "coat_theme_pastel": "Pastel",
        "coat_theme_mono": "Monochrome",
        "backup_title": "Fichier de réglages",
        "export": "Exporter les réglages…",
        "import": "Importer les réglages…",
        "export_dialog": "Exporter les réglages",
        "import_dialog": "Importer les réglages",
        "export_done": "Réglages exportés.",
        "export_failed": "Impossible d'exporter ce fichier.",
        "import_done": "Réglages importés.",
        "import_failed": "Impossible d'importer ce fichier.",
        "autostart_on": "Démarrage automatique activé",
        "autostart_off": "Démarrage automatique désactivé",
        "roam_zone_title": "Zone de promenade",
        "roam_zone_whole": "Tout l’écran",
        "roam_zone_left": "Moitié gauche",
        "roam_zone_right": "Moitié droite",
        "roam_zone_top": "Moitié haute",
        "roam_zone_bottom": "Moitié basse",
        "roam_zone_center": "Centre",
        "screen_tip": "Utilisé au démarrage et pour limiter le mode libre à cet écran.",
        "present_title": "Mode présentation",
        "present_sub": "Suspendre l’animal pendant une réunion ou un partage d’écran, puis reprendre automatiquement.",
        "roam_zone_tip": "Limiter le mode libre à cette zone de l’écran.",
        "marker_title": "Pointeur et raccourci",
        "marker_style": "Style du repère",
        "marker_auto": "Automatique (quand le pointeur est masqué)",
        "marker_off": "Désactivé",
        "marker_dot": "Point",
        "marker_ring": "Anneau",
        "marker_paw": "Patte",
        "marker_size": "Taille du repère",
        "marker_color": "Couleur du repère",
        "color_pink": "Rose",
        "color_yellow": "Jaune",
        "color_cyan": "Cyan",
        "color_white": "Blanc",
        "color_black": "Noir",
        "shortcut_title": "Raccourci global",
        "shortcut_enable_title": "Activer le raccourci afficher/masquer",
        "shortcut_enable_sub": "Le raccourci met le compagnon en pause ou le reprend.",
        "shortcut_tip": "Utilisez Ctrl, Alt ou Meta avec une autre touche.",
        "shortcut_invalid": "Choisissez une touche avec Ctrl, Alt ou Meta.",
        "typing_title": "Masquer pendant la saisie",
        "typing_sub": "Masque le compagnon pendant la frappe, sans réinitialiser sa position.",
    },
    "ja": {
        "settings": "設定",
        "subtitle": "Deepin デスクトップで動物がポインターを追いかけます",
        "preview_title": "プレビュー",
        "preview_hint": "プレビュー内でポインターを動かし、クリックまたはドラッグしてください。",
        "behaviour_title": "動作",
        "sleep_title": "アイドル時に眠る",
        "sleep_sub": "動きがないまま休むと仲間は眠ります。",
        "still_title": "動きを減らす",
        "still_sub": "ポインターを追う間、動物を静止させます。",
        "toys_title": "静止時に遊ぶ",
        "toys_sub": "ポインターが動かないまま休むとおもちゃが現れます。",
        "sounds_title": "控えめな音",
        "sounds_sub": "クリック時、おもちゃ、ゴロゴロ、睡眠時に柔らかい音が鳴ります。",
        "scroll_title": "スクロールで回転",
        "scroll_sub": "ホイールや2本指スクロールで転がります。",
        "hide_pointer_title": "システムポインターを隠す",
        "hide_pointer_sub": "X11で動物の表示中に矢印を隠します。",
        "animal_title": "動物",
        "choose_animal": "仲間を選ぶ",
        "tracking_title": "追跡",
        "size": "サイズ",
        "gap": "ポインターとの間隔",
        "speed": "最大追跡速度",
        "language": "言語",
        "language_tip": "設定ウィンドウとトレイメニューの言語",
        "reset": "デフォルトに戻す",
        "reset_tip": "すべての設定を工場出荷時の値に戻す",
        "about": "情報",
        "about_tip": "Animals cursor for Deepin について",
        "close": "閉じる",
        "about_title": "Animals cursor for Deepin について",
        "about_desc": "Deepin デスクトップでポインターを追いかけるクリックスルーの仲間です。コアティ、Deepin アライグマ、または他の32匹から選べます。",
        "about_based_pre": "元のアプリ:",
        "about_based_post": "（danielc852 作）、Deepin 向けに調整。",
        "about_link": "Cat Cursor",
        "about_source": "ソースコード:",
        "companion_tab": "コンパニオン",
        "auto_language": "自動（システム）",
        "toy_delay": "おもちゃの遅延",
        "nap_delay": "昼寝の遅延",
        "wheel_steps": "ホイール感度",
        "wheel_steps_hint": "1回転に必要なステップ数（1 = 1ステップ）。",
        "volume": "音量",
        "test_sound": "音をテスト",
        "test_sound_tip": "短い音を再生します。コンパニオンが起動している必要があります。",
        "roam_title": "自由に歩く",
        "roam_size": "散歩時のサイズ",
        "roam_sub": "ポインターを追わずに一人で歩き回ります。",
        "fullscreen_title": "全画面で隠す",
        "fullscreen_sub": "動画、ゲーム、プレゼン中は隠します。",
        "autostart_title": "ログイン時に起動",
        "autostart_sub": "サインイン時にコンパニオンを起動します。",
        "system_title": "システム",
        "adjust_title": "時間と音",
        "second_title": "2匹目の動物",
        "none": "なし",
        "screen_title": "画面",
        "screen_auto": "自動",
        "screen_n": "画面 %d",
        "theme_title": "テーマ",
        "theme_auto": "自動（システム）",
        "theme_light": "ライト",
        "theme_dark": "ダーク",
        "profiles_title": "プロフィール",
        "profile_desktop": "デスクトップ",
        "profile_work": "仕事",
        "profile_night": "夜",
        "profile_apply": "適用",
        "profile_save": "保存",
        "profile_delete": "削除",
        "curious_title": "好奇心モード",
        "curious_sub": "ポインターの近くにいて見つめる。",
        "seasonal_title": "季節のアクセサリー",
        "seasonal_sub": "冬は小さな帽子、秋は葉っぱ。",
        "roam_walk": "散歩の間隔",
        "coat_theme_title": "毛色",
        "coat_theme_none": "オリジナル",
        "coat_theme_warm": "暖色",
        "coat_theme_cool": "寒色",
        "coat_theme_pastel": "パステル",
        "coat_theme_mono": "モノクロ",
        "backup_title": "設定ファイル",
        "export": "設定をエクスポート…",
        "import": "設定をインポート…",
        "export_dialog": "設定をエクスポート",
        "import_dialog": "設定をインポート",
        "export_done": "設定をエクスポートしました。",
        "export_failed": "このファイルはエクスポートできません。",
        "import_done": "設定をインポートしました。",
        "import_failed": "このファイルはインポートできません。",
        "autostart_on": "ログイン時の自動起動を有効にしました",
        "autostart_off": "ログイン時の自動起動を無効にしました",
        "roam_zone_title": "散歩エリア",
        "roam_zone_whole": "画面全体",
        "roam_zone_left": "左半分",
        "roam_zone_right": "右半分",
        "roam_zone_top": "上半分",
        "roam_zone_bottom": "下半分",
        "roam_zone_center": "中央",
        "screen_tip": "起動時と、自由散歩をこの画面に限定するときに使います。",
        "present_title": "プレゼンテーションモード",
        "present_sub": "会議や画面共有の間は一時停止し、終わると自動で再開します。",
        "roam_zone_tip": "自由散歩を画面のこの範囲に限定します。",
        "marker_title": "ポインターとショートカット",
        "marker_style": "マーカーのスタイル",
        "marker_auto": "自動（ポインター非表示時）",
        "marker_off": "オフ",
        "marker_dot": "ドット",
        "marker_ring": "リング",
        "marker_paw": "肉球",
        "marker_size": "マーカーのサイズ",
        "marker_color": "マーカーの色",
        "color_pink": "ピンク",
        "color_yellow": "黄",
        "color_cyan": "シアン",
        "color_white": "白",
        "color_black": "黒",
        "shortcut_title": "グローバルショートカット",
        "shortcut_enable_title": "表示/非表示のショートカットを有効にする",
        "shortcut_enable_sub": "ショートカットで仲間を一時停止/再開します。",
        "shortcut_tip": "Ctrl、Alt、Meta と別のキーを組み合わせます。",
        "shortcut_invalid": "Ctrl、Alt、Meta を含むキーを選んでください。",
        "typing_title": "入力中は隠す",
        "typing_sub": "キー入力中は仲間を隠し、位置はリセットしません。",
    },
    "pt": {
        "settings": "Configurações",
        "subtitle": "Os animais seguem o ponteiro na área de trabalho Deepin",
        "preview_title": "Pré-visualização",
        "preview_hint": "Mova o ponteiro na pré-visualização e clique ou arraste.",
        "behaviour_title": "Comportamento",
        "sleep_title": "Dormir em repouso",
        "sleep_sub": "O companheiro dorme após um descanso sem movimento.",
        "still_title": "Reduzir movimento",
        "still_sub": "Mantém o animal parado enquanto segue o ponteiro.",
        "toys_title": "Brincar em repouso",
        "toys_sub": "Um brinquedo aparece após um descanso sem mover o ponteiro.",
        "sounds_title": "Sons suaves",
        "sounds_sub": "Tons suaves ao clicar, quando surge o brinquedo, ao ronronar e ao dormir.",
        "scroll_title": "Girar ao rolar",
        "scroll_sub": "Gira com a roda do rato ou o deslocamento com dois dedos.",
        "hide_pointer_title": "Ocultar ponteiro do sistema",
        "hide_pointer_sub": "Oculta a seta no X11 enquanto o animal está visível.",
        "animal_title": "Animal",
        "choose_animal": "Escolha um companheiro",
        "tracking_title": "Rastreamento",
        "size": "Tamanho",
        "gap": "Distância do ponteiro",
        "speed": "Velocidade máxima",
        "language": "Idioma",
        "language_tip": "Idioma da janela de configurações e do menu da bandeja",
        "reset": "Restaurar padrões",
        "reset_tip": "Restaurar todas as configurações para os valores de fábrica",
        "about": "Sobre",
        "about_tip": "Sobre o Animals cursor for Deepin",
        "close": "Fechar",
        "about_title": "Sobre o Animals cursor for Deepin",
        "about_desc": "Um companheiro transparente que segue o ponteiro na área de trabalho Deepin. Escolha o Coati, o guaxinim Deepin ou um dos outros 32 animais.",
        "about_based_pre": "Baseado em",
        "about_based_post": "de danielc852, adaptado para Deepin.",
        "about_link": "Cat Cursor",
        "about_source": "Código-fonte:",
        "companion_tab": "Companheiro",
        "auto_language": "Automático (sistema)",
        "toy_delay": "Atraso do brinquedo",
        "nap_delay": "Atraso da sesta",
        "wheel_steps": "Sensibilidade da roda",
        "wheel_steps_hint": "Passos para uma volta (1 = um passo).",
        "volume": "Volume do som",
        "test_sound": "Testar som",
        "test_sound_tip": "Reproduz os tons curtos. O companheiro tem de estar ativo.",
        "roam_title": "Andar livremente",
        "roam_size": "Tamanho ao passear",
        "roam_sub": "Andar sozinho sem seguir o ponteiro.",
        "fullscreen_title": "Ocultar em ecrã inteiro",
        "fullscreen_sub": "Ocultar em vídeos, jogos e apresentações.",
        "autostart_title": "Iniciar ao iniciar sessão",
        "autostart_sub": "Iniciar o companheiro ao entrar na sessão.",
        "system_title": "Sistema",
        "adjust_title": "Tempos e som",
        "second_title": "Segundo animal",
        "none": "Nenhum",
        "screen_title": "Tela",
        "screen_auto": "Automático",
        "screen_n": "Ecrã %d",
        "theme_title": "Tema",
        "theme_auto": "Automático (sistema)",
        "theme_light": "Claro",
        "theme_dark": "Escuro",
        "profiles_title": "Perfis",
        "profile_desktop": "Ambiente de trabalho",
        "profile_work": "Trabalho",
        "profile_night": "Noite",
        "profile_apply": "Aplicar",
        "profile_save": "Guardar",
        "profile_delete": "Eliminar",
        "curious_title": "Modo curioso",
        "curious_sub": "Ficar perto do ponteiro e olhar para ele.",
        "seasonal_title": "Acessórios sazonais",
        "seasonal_sub": "Um pequeno chapéu no inverno e uma folha no outono.",
        "roam_walk": "Pausa do passeio",
        "coat_theme_title": "Cores da pelagem",
        "coat_theme_none": "Original",
        "coat_theme_warm": "Quente",
        "coat_theme_cool": "Frio",
        "coat_theme_pastel": "Pastel",
        "coat_theme_mono": "Monocromático",
        "backup_title": "Ficheiro de definições",
        "export": "Exportar definições…",
        "import": "Importar definições…",
        "export_dialog": "Exportar definições",
        "import_dialog": "Importar definições",
        "export_done": "Definições exportadas.",
        "export_failed": "Não foi possível exportar este ficheiro.",
        "import_done": "Definições importadas.",
        "import_failed": "Não foi possível importar este ficheiro.",
        "autostart_on": "Início automático ativado",
        "autostart_off": "Início automático desativado",
        "roam_zone_title": "Área de passeio",
        "roam_zone_whole": "Tela inteira",
        "roam_zone_left": "Metade esquerda",
        "roam_zone_right": "Metade direita",
        "roam_zone_top": "Metade superior",
        "roam_zone_bottom": "Metade inferior",
        "roam_zone_center": "Centro",
        "screen_tip": "Usado ao iniciar e para limitar o passeio livre a esta tela.",
        "present_title": "Modo apresentação",
        "present_sub": "Pausa durante reuniões e compartilhamento de tela e retoma automaticamente.",
        "roam_zone_tip": "Limita o passeio livre a esta parte da tela.",
        "marker_title": "Ponteiro e atalho",
        "marker_style": "Estilo do marcador",
        "marker_auto": "Automático (quando o ponteiro está oculto)",
        "marker_off": "Desligado",
        "marker_dot": "Ponto",
        "marker_ring": "Anel",
        "marker_paw": "Patinha",
        "marker_size": "Tamanho do marcador",
        "marker_color": "Cor do marcador",
        "color_pink": "Rosa",
        "color_yellow": "Amarelo",
        "color_cyan": "Ciano",
        "color_white": "Branco",
        "color_black": "Preto",
        "shortcut_title": "Atalho global",
        "shortcut_enable_title": "Ativar atalho para mostrar/ocultar",
        "shortcut_enable_sub": "O atalho pausa ou retoma o companheiro.",
        "shortcut_tip": "Use Ctrl, Alt ou Meta com outra tecla.",
        "shortcut_invalid": "Escolha uma tecla com Ctrl, Alt ou Meta.",
        "typing_title": "Ocultar ao digitar",
        "typing_sub": "Oculta o companheiro ao digitar, sem reiniciar a posição.",
    },
    "th": {
        "settings": "การตั้งค่า",
        "subtitle": "สัตว์จะติดตามตัวชี้บนเดสก์ท็อป Deepin",
        "preview_title": "ตัวอย่าง",
        "preview_hint": "เลื่อนตัวชี้ในตัวอย่างแล้วคลิกหรือลาก",
        "behaviour_title": "การทำงาน",
        "sleep_title": "นอนเมื่อไม่ได้ใช้งาน",
        "sleep_sub": "เพื่อนจะหลับหลังจากพักโดยไม่มีการเคลื่อนไหว",
        "still_title": "ลดการเคลื่อนไหว",
        "still_sub": "ทำให้สัตว์อยู่นิ่งขณะติดตามตัวชี้",
        "toys_title": "เล่นเมื่ออยู่นิ่ง",
        "toys_sub": "ของเล่นจะปรากฏหลังพักโดยตัวชี้ไม่ขยับ",
        "sounds_title": "เสียงเบา ๆ",
        "sounds_sub": "เสียงนุ่มเมื่อคลิก เมื่อของเล่นปรากฏ เมื่อคราง และเมื่อหลับ",
        "scroll_title": "กลิ้งเมื่อเลื่อน",
        "scroll_sub": "กลิ้งเมื่อหมุนล้อเมาส์หรือเลื่อนสองนิ้ว",
        "hide_pointer_title": "ซ่อนตัวชี้ระบบ",
        "hide_pointer_sub": "ซ่อนลูกศรบน X11 ขณะแสดงสัตว์",
        "animal_title": "สัตว์",
        "choose_animal": "เลือกเพื่อน",
        "tracking_title": "การติดตาม",
        "size": "ขนาด",
        "gap": "ระยะห่างจากตัวชี้",
        "speed": "ความเร็วสูงสุด",
        "language": "ภาษา",
        "language_tip": "ภาษาของหน้าต่างการตั้งค่าและเมนูถาด",
        "reset": "รีเซ็ตเป็นค่าเริ่มต้น",
        "reset_tip": "คืนการตั้งค่าทั้งหมดเป็นค่าเริ่มต้นจากโรงงาน",
        "about": "เกี่ยวกับ",
        "about_tip": "เกี่ยวกับ Animals cursor for Deepin",
        "close": "ปิด",
        "about_title": "เกี่ยวกับ Animals cursor for Deepin",
        "about_desc": "เพื่อนโปร่งใสที่ติดตามตัวชี้บนเดสก์ท็อป Deepin เลือกโคอาติ แรคคูน Deepin หรือสัตว์อื่นอีก 32 ชนิด",
        "about_based_pre": "อิงจาก",
        "about_based_post": "โดย danielc852 ปรับสำหรับ Deepin",
        "about_link": "Cat Cursor",
        "about_source": "ซอร์สโค้ด:",
        "companion_tab": "คู่หู",
        "auto_language": "อัตโนมัติ (ระบบ)",
        "toy_delay": "หน่วงเวลาของเล่น",
        "nap_delay": "หน่วงเวลานอน",
        "wheel_steps": "ความไวล้อเมาส์",
        "wheel_steps_hint": "ขั้นที่ต้องใช้ต่อการกลิ้งหนึ่งครั้ง (1 = หนึ่งขั้น)",
        "volume": "ระดับเสียง",
        "test_sound": "ทดสอบเสียง",
        "test_sound_tip": "เล่นเสียงสั้น ๆ ต้องเปิดโปรแกรมคู่หูอยู่",
        "roam_title": "เดินเล่นอิสระ",
        "roam_size": "ขนาดเมื่อเดินเล่น",
        "roam_sub": "เดินเองโดยไม่ตามตัวชี้",
        "fullscreen_title": "ซ่อนเมื่อเต็มจอ",
        "fullscreen_sub": "ซ่อนระหว่างดูวิดีโอ เล่นเกม หรือนำเสนอ",
        "autostart_title": "เริ่มเมื่อเข้าสู่ระบบ",
        "autostart_sub": "เปิดโปรแกรมคู่หูเมื่อเข้าสู่ระบบ",
        "system_title": "ระบบ",
        "adjust_title": "เวลาและเสียง",
        "second_title": "สัตว์ตัวที่สอง",
        "none": "ไม่มี",
        "screen_title": "หน้าจอ",
        "screen_auto": "อัตโนมัติ",
        "screen_n": "จอ %d",
        "theme_title": "ธีม",
        "theme_auto": "อัตโนมัติ (ระบบ)",
        "theme_light": "สว่าง",
        "theme_dark": "มืด",
        "profiles_title": "โปรไฟล์",
        "profile_desktop": "เดสก์ท็อป",
        "profile_work": "ทำงาน",
        "profile_night": "กลางคืน",
        "profile_apply": "ใช้",
        "profile_save": "บันทึก",
        "profile_delete": "ลบ",
        "curious_title": "โหมดอยากรู้อยากเห็น",
        "curious_sub": "อยู่ใกล้เคียงและมองตามตัวชี้",
        "seasonal_title": "เครื่องประดับตามฤดูกาล",
        "seasonal_sub": "หมวกเล็กในฤดูหนาวและใบไม้ในฤดูใบไม้ร่วง",
        "roam_walk": "ช่วงพักเดิน",
        "coat_theme_title": "สีขน",
        "coat_theme_none": "เดิม",
        "coat_theme_warm": "โทนอุ่น",
        "coat_theme_cool": "โทนเย็น",
        "coat_theme_pastel": "พาสเทล",
        "coat_theme_mono": "ขาวดำ",
        "backup_title": "ไฟล์การตั้งค่า",
        "export": "ส่งออกการตั้งค่า…",
        "import": "นำเข้าการตั้งค่า…",
        "export_dialog": "ส่งออกการตั้งค่า",
        "import_dialog": "นำเข้าการตั้งค่า",
        "export_done": "ส่งออกการตั้งค่าแล้ว",
        "export_failed": "ไม่สามารถส่งออกไฟล์นี้ได้",
        "import_done": "นำเข้าการตั้งค่าแล้ว",
        "import_failed": "ไม่สามารถนำเข้าไฟล์นี้ได้",
        "autostart_on": "เปิดใช้งานเริ่มอัตโนมัติเมื่อเข้าสู่ระบบ",
        "autostart_off": "ปิดใช้งานเริ่มอัตโนมัติเมื่อเข้าสู่ระบบ",
        "roam_zone_title": "พื้นที่เดินเล่น",
        "roam_zone_whole": "ทั้งหน้าจอ",
        "roam_zone_left": "ครึ่งซ้าย",
        "roam_zone_right": "ครึ่งขวา",
        "roam_zone_top": "ครึ่งบน",
        "roam_zone_bottom": "ครึ่งล่าง",
        "roam_zone_center": "กลาง",
        "screen_tip": "ใช้ตอนเริ่มและจำกัดการเดินเล่นอิสระให้อยู่บนจอนี้",
        "present_title": "โหมดนำเสนอ",
        "present_sub": "หยุดชั่วคราวระหว่างการประชุมหรือแชร์หน้าจอ แล้วกลับมาทำงานเอง",
        "roam_zone_tip": "จำกัดการเดินเล่นอิสระให้อยู่เพียงส่วนนี้ของหน้าจอ",
        "marker_title": "ตัวชี้และปุ่มลัด",
        "marker_style": "รูปแบบเครื่องหมาย",
        "marker_auto": "อัตโนมัติ (เมื่อซ่อนตัวชี้)",
        "marker_off": "ปิด",
        "marker_dot": "จุด",
        "marker_ring": "วงแหวน",
        "marker_paw": "อุ้งเท้า",
        "marker_size": "ขนาดเครื่องหมาย",
        "marker_color": "สีเครื่องหมาย",
        "color_pink": "ชมพู",
        "color_yellow": "เหลือง",
        "color_cyan": "ฟ้า",
        "color_white": "ขาว",
        "color_black": "ดำ",
        "shortcut_title": "ปุ่มลัดทั่วระบบ",
        "shortcut_enable_title": "เปิดใช้ปุ่มลัดแสดง/ซ่อน",
        "shortcut_enable_sub": "กดปุ่มลัดเพื่อหยุดหรือเล่นต่อ",
        "shortcut_tip": "ใช้ Ctrl, Alt หรือ Meta ร่วมกับปุ่มอื่น",
        "shortcut_invalid": "เลือกปุ่มพร้อม Ctrl, Alt หรือ Meta",
        "typing_title": "ซ่อนขณะพิมพ์",
        "typing_sub": "ซ่อนสัตว์ขณะกดปุ่ม โดยไม่รีเซ็ตตำแหน่ง",
    },
    "zh": {
        "settings": "设置",
        "subtitle": "动物会在 Deepin 桌面上跟随指针",
        "preview_title": "预览",
        "preview_hint": "在预览中移动指针并单击或拖动。",
        "behaviour_title": "行为",
        "sleep_title": "空闲时睡觉",
        "sleep_sub": "静止休息一段时间后，伙伴会小睡。",
        "still_title": "减少动作",
        "still_sub": "跟随指针时让动物保持不动。",
        "toys_title": "静止时玩耍",
        "toys_sub": "指针静止休息一段时间后会出现玩具。",
        "sounds_title": "轻柔声音",
        "sounds_sub": "点击、出现玩具、呼噜和睡觉时播放轻柔音调。",
        "scroll_title": "滚动时翻滚",
        "scroll_sub": "转动滚轮或用双指滚动时翻滚。",
        "hide_pointer_title": "隐藏系统指针",
        "hide_pointer_sub": "在 X11 上显示动物时隐藏箭头。",
        "animal_title": "动物",
        "choose_animal": "选择伙伴",
        "tracking_title": "跟踪",
        "size": "大小",
        "gap": "指针间距",
        "speed": "最大跟随速度",
        "language": "语言",
        "language_tip": "设置窗口和托盘菜单的语言",
        "reset": "恢复默认",
        "reset_tip": "将所有设置恢复为出厂默认值",
        "about": "关于",
        "about_tip": "关于 Animals cursor for Deepin",
        "close": "关闭",
        "about_title": "关于 Animals cursor for Deepin",
        "about_desc": "在 Deepin 桌面上跟随指针的点击穿透伙伴。可选择长鼻浣熊、Deepin 浣熊或其他 32 种动物。",
        "about_based_pre": "基于",
        "about_based_post": "作者 danielc852，为 Deepin 适配。",
        "about_link": "Cat Cursor",
        "about_source": "源代码：",
        "companion_tab": "伙伴",
        "auto_language": "自动（系统）",
        "toy_delay": "玩具延迟",
        "nap_delay": "午睡延迟",
        "wheel_steps": "滚轮灵敏度",
        "wheel_steps_hint": "翻滚一次所需的步数（1 = 一步）。",
        "volume": "音量",
        "test_sound": "测试声音",
        "test_sound_tip": "播放短音。伙伴程序必须正在运行。",
        "roam_title": "自由漫步",
        "roam_size": "散步时大小",
        "roam_sub": "不跟随指针，独自走动。",
        "fullscreen_title": "全屏时隐藏",
        "fullscreen_sub": "在视频、游戏和演示时隐藏。",
        "autostart_title": "登录时启动",
        "autostart_sub": "登录时启动伙伴。",
        "system_title": "系统",
        "adjust_title": "时间和声音",
        "second_title": "第二个动物",
        "none": "无",
        "screen_title": "屏幕",
        "screen_auto": "自动",
        "screen_n": "屏幕 %d",
        "theme_title": "主题",
        "theme_auto": "自动（系统）",
        "theme_light": "浅色",
        "theme_dark": "深色",
        "profiles_title": "配置文件",
        "profile_desktop": "桌面",
        "profile_work": "工作",
        "profile_night": "夜间",
        "profile_apply": "应用",
        "profile_save": "保存",
        "profile_delete": "删除",
        "curious_title": "好奇模式",
        "curious_sub": "靠近指针并注视它。",
        "seasonal_title": "季节配饰",
        "seasonal_sub": "冬天的小帽子，秋天的叶子。",
        "roam_walk": "散步间隔",
        "coat_theme_title": "毛色",
        "coat_theme_none": "原始",
        "coat_theme_warm": "暖色",
        "coat_theme_cool": "冷色",
        "coat_theme_pastel": "柔和",
        "coat_theme_mono": "单色",
        "backup_title": "设置文件",
        "export": "导出设置…",
        "import": "导入设置…",
        "export_dialog": "导出设置",
        "import_dialog": "导入设置",
        "export_done": "设置已导出。",
        "export_failed": "无法导出此文件。",
        "import_done": "设置已导入。",
        "import_failed": "无法导入此文件。",
        "autostart_on": "已启用登录时启动",
        "autostart_off": "已禁用登录时启动",
        "roam_zone_title": "活动区域",
        "roam_zone_whole": "整个屏幕",
        "roam_zone_left": "左半屏",
        "roam_zone_right": "右半屏",
        "roam_zone_top": "上半屏",
        "roam_zone_bottom": "下半屏",
        "roam_zone_center": "中央",
        "screen_tip": "用于启动位置，并把自由活动限制在这个屏幕上。",
        "present_title": "演示模式",
        "present_sub": "在会议或屏幕共享期间暂停，结束后自动恢复。",
        "roam_zone_tip": "把自由活动限制在屏幕的这个区域内。",
        "marker_title": "指针与快捷键",
        "marker_style": "标记样式",
        "marker_auto": "自动（隐藏指针时）",
        "marker_off": "关闭",
        "marker_dot": "圆点",
        "marker_ring": "圆环",
        "marker_paw": "爪印",
        "marker_size": "标记大小",
        "marker_color": "标记颜色",
        "color_pink": "粉色",
        "color_yellow": "黄色",
        "color_cyan": "青色",
        "color_white": "白色",
        "color_black": "黑色",
        "shortcut_title": "全局快捷键",
        "shortcut_enable_title": "启用显示/隐藏快捷键",
        "shortcut_enable_sub": "按快捷键暂停或继续伙伴。",
        "shortcut_tip": "使用 Ctrl、Alt 或 Meta 加另一个键。",
        "shortcut_invalid": "请选择带 Ctrl、Alt 或 Meta 的按键。",
        "typing_title": "输入时隐藏",
        "typing_sub": "按键时隐藏伙伴，不重置位置。",
    },
}

FALLBACK_ACCENT = "#0081ff"


def detect_language() -> str:
    for name in ("LC_ALL", "LC_MESSAGES", "LANG"):
        value = os.environ.get(name)
        if not value:
            continue
        code = value.replace("-", "_").split(".")[0].split("_")[0].split("@")[0].lower()
        if code in TEXTS:
            return code
        return "en"
    return "en"


def effective_language(lang: str) -> str:
    if lang in TEXTS:
        return lang
    return detect_language()


def tr(lang: str, key: str) -> str:
    table = TEXTS.get(lang, TEXTS["en"])
    return table.get(key, TEXTS["en"].get(key, key))


def animal_name(lang: str, index: int) -> str:
    table = ANIMALS.get(lang, ANIMALS["en"])
    if 0 <= index < len(table):
        return table[index]
    return ""


def config_path() -> Path:
    base = os.environ.get("XDG_CONFIG_HOME") or os.path.join(
        os.path.expanduser("~"), ".config")
    return Path(base) / "cat-cursor-desktop" / "preferences.json"


def log_error(message: str) -> None:
    """Append a diagnostic line to the same error.log as the companion."""
    try:
        path = config_path().parent / "error.log"
        path.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
        with path.open("a", encoding="utf-8") as f:
            f.write(time.strftime("%Y-%m-%d %H:%M:%S ") + message + "\n")
    except OSError:
        pass


def clamp_settings(v: dict) -> None:
    v["Coat"] = max(0, min(len(NAMES) - 1, int(v.get("Coat", 0))))
    v["Size"] = max(32, min(116, int(v.get("Size", 56))))
    v["Gap"] = max(0, min(32, int(v.get("Gap", 8))))
    v["Speed"] = max(0, min(100, int(v.get("Speed", 64))))
    v["ToyDelay"] = max(3, min(60, int(v.get("ToyDelay", 10))))
    v["NapDelay"] = max(3, min(60, int(v.get("NapDelay", 7))))
    v["Volume"] = max(0, min(100, int(v.get("Volume", 60))))
    v["ScrollSteps"] = max(1, min(5, int(v.get("ScrollSteps", 1))))
    v["RoamSize"] = max(32, min(116, int(v.get("RoamSize", 56))))
    v["RoamWalk"] = max(2, min(30, int(v.get("RoamWalk", 8))))
    v["SecondCoat"] = max(-1, min(len(NAMES) - 1, int(v.get("SecondCoat", -1))))
    v["Screen"] = max(-1, min(7, int(v.get("Screen", -1))))
    if v.get("RoamZone") not in ("", "left", "right", "top", "bottom", "center"):
        v["RoamZone"] = ""
    if v.get("Language") not in LANG_CODES:
        v["Language"] = ""
    if v.get("Theme") not in ("", "light", "dark"):
        v["Theme"] = ""
    if v.get("CoatTheme") not in ("", "warm", "cool", "pastel", "mono"):
        v["CoatTheme"] = ""
    if v.get("PointerMark") not in ("", "off", "dot", "ring", "paw"):
        v["PointerMark"] = ""
    v["PointerMarkSize"] = max(6, min(32, int(v.get("PointerMarkSize", 12))))
    if not isinstance(v.get("PointerMarkColor"), str) or not re.fullmatch(r"#[0-9a-fA-F]{6}", v["PointerMarkColor"]):
        v["PointerMarkColor"] = "#ff4d8d"
    if not isinstance(v.get("Shortcut"), str) or not valid_shortcut(v["Shortcut"]):
        v["Shortcut"] = SHORTCUT_DEFAULT
    if not isinstance(v.get("ShortcutEnabled"), bool):
        v["ShortcutEnabled"] = True
    if not isinstance(v.get("HideTyping"), bool):
        v["HideTyping"] = False


def runtime_dir() -> Path:
    base = os.environ.get("XDG_RUNTIME_DIR") or "/tmp"
    path = Path(base) / f"cat-cursor-{os.getuid()}"
    path.mkdir(parents=True, exist_ok=True, mode=0o700)
    return path


def icon_path(index: int) -> str:
    for base in (SCRIPT_DIR / "icons", SCRIPT_DIR.parent / "out" / "Settings"):
        path = base / f"{index}.png"
        if path.exists():
            return str(path)
    return ""


def app_icon_path() -> str:
    candidates = (
        SCRIPT_DIR / "icons" / "app.png",
        SCRIPT_DIR.parent / "assets" / "animals-cursor.png",
        SCRIPT_DIR.parent / "out" / "icon.png",
    )
    for path in candidates:
        if path.exists():
            return str(path)
    return icon_path(0)


# --- Theme and palette (portail XDG, sinon palette Qt) --------------------
def _read_portal(namespace: str, key: str):
    try:
        from PyQt6.QtDBus import QDBus, QDBusConnection, QDBusMessage, QDBusVariant
        bus = QDBusConnection.sessionBus()
        if not bus.isConnected():
            return None
        msg = QDBusMessage.createMethodCall(
            "org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop",
            "org.freedesktop.portal.Settings", "Read")
        msg.setArguments([namespace, key])
        reply = bus.call(msg, QDBus.CallMode.Block, 800)
        if reply.type() != QDBusMessage.MessageType.ReplyMessage or not reply.arguments():
            return None
        value = reply.arguments()[0]
        for _ in range(4):
            if isinstance(value, QDBusVariant):
                value = value.variant()
            else:
                break
        return value
    except Exception:
        return None


def get_dark() -> bool:
    scheme = _read_portal("org.freedesktop.appearance", "color-scheme")
    try:
        if scheme is not None:
            value = int(scheme)
            if value == 1:
                return True
            if value == 2:
                return False
    except (TypeError, ValueError):
        pass
    if os.environ.get("GTK_THEME", "").lower().endswith(":dark"):
        return True
    app = QApplication.instance()
    if app is not None:
        return app.palette().color(QPalette.ColorRole.Window).lightness() < 128
    return False


def get_accent() -> str:
    value = _read_portal("org.freedesktop.appearance", "accent-color")
    if isinstance(value, (list, tuple)) and len(value) == 3:
        try:
            r, g, b = (max(0.0, min(1.0, float(c))) for c in value)
            return "#%02x%02x%02x" % (round(r * 255), round(g * 255), round(b * 255))
        except (TypeError, ValueError):
            pass
    try:
        app = QApplication.instance()
        if app is not None:
            color = app.palette().color(QPalette.ColorRole.Highlight)
            if color.isValid():
                return color.name()
    except Exception:
        pass
    return FALLBACK_ACCENT


def build_palette(dark: bool, accent_hex: str) -> QPalette:
    accent = QColor(accent_hex)
    if not accent.isValid():
        accent = QColor(FALLBACK_ACCENT)
    R, G = QPalette.ColorRole, QPalette.ColorGroup
    p = QPalette()
    if dark:
        colors = {
            R.Window: QColor("#202020"), R.Base: QColor("#2a2a2a"),
            R.AlternateBase: QColor("#252525"), R.Button: QColor("#303030"),
            R.Text: QColor(255, 255, 255, 217), R.WindowText: QColor(255, 255, 255, 217),
            R.ButtonText: QColor(255, 255, 255, 217), R.Mid: QColor("#3a3a3a"),
            R.Dark: QColor("#111111"), R.Light: QColor("#4a4a4a"),
            R.Midlight: QColor("#353535"), R.PlaceholderText: QColor(255, 255, 255, 115),
        }
    else:
        colors = {
            R.Window: QColor("#f8f8f8"), R.Base: QColor("#ffffff"),
            R.AlternateBase: QColor("#f0f0f0"), R.Button: QColor("#e5e5e5"),
            R.Text: QColor(0, 0, 0, 178), R.WindowText: QColor(0, 0, 0, 178),
            R.ButtonText: QColor(0, 0, 0, 178), R.Mid: QColor("#e4e4e4"),
            R.Dark: QColor("#e3e3e3"), R.Light: QColor("#e6e6e6"),
            R.Midlight: QColor("#e5e5e5"), R.PlaceholderText: QColor(0, 0, 0, 90),
        }
    for role, color in colors.items():
        p.setColor(role, color)
    for role in (R.WindowText, R.Text, R.ButtonText):
        p.setColor(G.Disabled, role, QColor(0, 0, 0, 110) if not dark else QColor(255, 255, 255, 110))
    p.setColor(R.Highlight, accent)
    p.setColor(R.HighlightedText, QColor("#ffffff"))
    p.setColor(R.Link, accent)
    p.setColor(R.ToolTipBase, colors[R.Base])
    p.setColor(R.ToolTipText, colors[R.Text])
    if hasattr(R, "Accent"):
        p.setColor(R.Accent, accent)
    return p


def _rgba(hex_color: str, alpha: float) -> str:
    h = hex_color.lstrip("#")
    if len(h) == 3:
        h = "".join(c * 2 for c in h)
    try:
        r, g, b = int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16)
    except ValueError:
        r, g, b = 0, 129, 255
    return f"rgba({r}, {g}, {b}, {alpha})"


def get_css(accent_hex: str, dark: bool, base_px: float) -> str:
    if dark:
        text = "rgba(255, 255, 255, 0.85)"
        text_dim = "rgba(255, 255, 255, 0.55)"
        text_mute = "rgba(255, 255, 255, 0.45)"
        choice_hover = "rgba(255, 255, 255, 0.08)"
    else:
        text = "rgba(0, 0, 0, 0.80)"
        text_dim = "rgba(0, 0, 0, 0.55)"
        text_mute = "rgba(0, 0, 0, 0.45)"
        choice_hover = "rgba(0, 0, 0, 0.05)"
    px = lambda factor=1.0: f"{max(1.0, round(base_px * factor, 1)):g}px"
    return f"""
QWidget[cssClass~="sc-window"] {{ color: {text}; }}
QLabel {{ background: transparent; }}
QLabel[cssClass~="sc-card-title"] {{ font-weight: 600; color: {text}; }}
QLabel[cssClass~="sc-card-subtitle"] {{ color: {text_dim}; }}
QLabel[cssClass~="sc-row-label"] {{ color: {text_dim}; }}
QLabel[cssClass~="sc-value"] {{ font-weight: 600; color: {text}; }}
QLabel[cssClass~="sc-hint"] {{ font-size: {px(0.86)}; color: {text_dim}; }}
QLabel[cssClass~="sc-big-value"] {{ font-size: {px(1.8)}; font-weight: 600; color: {text}; }}
QLabel[cssClass~="sc-big-unit"] {{ font-size: {px(1.0)}; font-weight: 500; color: {text_mute}; }}
QLabel[cssClass~="sc-welcome-title"] {{ font-size: {px(1.6)}; font-weight: 700; color: {text}; }}
QLabel[cssClass~="sc-welcome-sub"] {{ font-size: {px(1.0)}; color: {text_dim}; }}
QToolButton[cssClass~="sc-icon-choice"] {{
    background: transparent; border: 2px solid transparent;
    border-radius: 12px; padding: 4px;
}}
QToolButton[cssClass~="sc-icon-choice"]:hover {{ background-color: {choice_hover}; }}
QToolButton[cssClass~="sc-icon-choice"][selected="true"] {{
    border-color: {accent_hex}; background-color: {_rgba(accent_hex, 0.14)};
}}
QTabWidget::pane {{ border: none; background: transparent; }}
QTabBar::tab {{
    background: transparent; color: {text_dim}; padding: 6px 16px;
    border-radius: 8px; margin-right: 4px;
}}
QTabBar::tab:selected {{ background-color: {choice_hover}; color: {text}; font-weight: 600; }}
QTabBar::tab:hover {{ color: {text}; }}
"""


def set_css(widget: QWidget, *classes: str) -> QWidget:
    widget.setProperty("cssClass", " ".join(c for c in classes if c))
    try:
        style = widget.style()
        style.unpolish(widget)
        style.polish(widget)
    except Exception:
        pass
    return widget


def _repolish(widget: QWidget) -> None:
    try:
        style = widget.style()
        style.unpolish(widget)
        style.polish(widget)
    except Exception:
        pass


def _label(text: str = "", css: Optional[str] = None, wrap: bool = False) -> QLabel:
    lbl = QLabel(text)
    if css:
        set_css(lbl, *css.split())
    lbl.setWordWrap(wrap)
    if wrap:
        lbl.setSizePolicy(QSizePolicy.Policy.Expanding, QSizePolicy.Policy.Minimum)
    return lbl


def _card(title: str = "", subtitle: str = "") -> tuple[QGroupBox, QVBoxLayout]:
    card = QGroupBox(title)
    lay = QVBoxLayout(card)
    lay.setContentsMargins(16, 26 if title else 16, 16, 16)
    lay.setSpacing(10)
    if subtitle:
        lay.addWidget(_label(subtitle, "sc-card-subtitle", wrap=True))
    return card, lay


# --- Deepin switch --------------------------------------------------------
class Switch(QAbstractButton):
    RADIUS = 6.0

    def __init__(self, checked: bool = False, parent: Optional[QWidget] = None) -> None:
        super().__init__(parent)
        self.setCheckable(True)
        self.setFixedSize(50, 24)
        self.setCursor(Qt.CursorShape.PointingHandCursor)
        self.setFocusPolicy(Qt.FocusPolicy.StrongFocus)
        self.setChecked(bool(checked))
        self._knob = 1.0 if checked else 0.0
        self._anim = QPropertyAnimation(self, b"knob", self)
        self._anim.setDuration(160)
        self.toggled.connect(self._animate)

    def _animate(self, on: bool) -> None:
        self._anim.stop()
        self._anim.setStartValue(self._knob)
        self._anim.setEndValue(1.0 if on else 0.0)
        self._anim.start()

    def _get_knob(self) -> float:
        return self._knob

    def _set_knob(self, value: float) -> None:
        self._knob = float(value)
        self.update()

    knob = pyqtProperty(float, _get_knob, _set_knob)

    def keyPressEvent(self, event) -> None:
        if event.key() in (Qt.Key.Key_Return, Qt.Key.Key_Enter):
            self.toggle()
            event.accept()
            return
        super().keyPressEvent(event)

    def paintEvent(self, _event) -> None:
        painter = QPainter(self)
        painter.setRenderHint(QPainter.RenderHint.Antialiasing, True)
        painter.setPen(Qt.PenStyle.NoPen)
        if not self.isEnabled():
            painter.setOpacity(0.4)
        pal = self.palette()
        dark = pal.color(QPalette.ColorRole.Window).lightness() < 128
        track = QColor(255, 255, 255, 56) if dark else QColor(195, 195, 195)
        off = QColor(255, 255, 255, 170) if dark else QColor(128, 128, 128)
        on = pal.color(QPalette.ColorRole.Highlight)
        t = max(0.0, min(1.0, self._knob))
        knob = QColor(
            round(off.red() + (on.red() - off.red()) * t),
            round(off.green() + (on.green() - off.green()) * t),
            round(off.blue() + (on.blue() - off.blue()) * t),
            round(off.alpha() + (on.alpha() - off.alpha()) * t),
        )
        w, h = float(self.width()), float(self.height())
        painter.setBrush(track)
        painter.drawRoundedRect(QRectF(0, 0, w, h), self.RADIUS, self.RADIUS)
        knob_w = w / 2.0
        painter.setBrush(knob)
        painter.drawRoundedRect(QRectF((w - knob_w) * t, 0, knob_w, h),
                                self.RADIUS, self.RADIUS)
        if self.hasFocus():
            painter.setBrush(Qt.BrushStyle.NoBrush)
            painter.setPen(QPen(on, 1.4))
            painter.drawRoundedRect(QRectF(0.7, 0.7, w - 1.4, h - 1.4),
                                    self.RADIUS - 0.7, self.RADIUS - 0.7)
        painter.end()


# --- Live preview view ----------------------------------------------------
class PreviewView(QWidget):
    """Shows the live frame drawn by the Go app, or a portrait as fallback."""

    def __init__(self, parent: Optional[QWidget] = None) -> None:
        super().__init__(parent)
        self.setFixedSize(360, 190)
        self.setMouseTracking(True)
        self.frame: Optional[QPixmap] = None
        self.portrait: Optional[QPixmap] = None
        self.name = ""
        self.mouse = QPoint(-1, -1)
        self.buttons = 0

    def set_portrait(self, path: str, name: str) -> None:
        self.portrait = QPixmap(path) if path else None
        self.name = name
        self.update()

    def set_name(self, name: str) -> None:
        self.name = name
        self.update()

    def set_frame(self, image: Optional[QImage]) -> None:
        self.frame = QPixmap.fromImage(image) if image is not None and not image.isNull() else None
        self.update()

    def _local(self, event) -> QPoint:
        return event.position().toPoint()

    def mouseMoveEvent(self, event) -> None:
        self.mouse = self._local(event)
        super().mouseMoveEvent(event)

    def mousePressEvent(self, event) -> None:
        self.mouse = self._local(event)
        if event.button() == Qt.MouseButton.LeftButton:
            self.buttons |= 1
        elif event.button() == Qt.MouseButton.RightButton:
            self.buttons |= 2
        elif event.button() == Qt.MouseButton.MiddleButton:
            self.buttons |= 4
        super().mousePressEvent(event)

    def mouseReleaseEvent(self, event) -> None:
        self.mouse = self._local(event)
        if event.button() == Qt.MouseButton.LeftButton:
            self.buttons &= ~1
        elif event.button() == Qt.MouseButton.RightButton:
            self.buttons &= ~2
        elif event.button() == Qt.MouseButton.MiddleButton:
            self.buttons &= ~4
        super().mouseReleaseEvent(event)

    def leaveEvent(self, event) -> None:
        self.mouse = QPoint(-1, -1)
        self.buttons = 0
        super().leaveEvent(event)

    def paintEvent(self, _event) -> None:
        painter = QPainter(self)
        painter.setRenderHint(QPainter.RenderHint.Antialiasing, True)
        painter.setRenderHint(QPainter.RenderHint.SmoothPixmapTransform, True)
        w, h = self.width(), self.height()
        if self.frame is not None:
            painter.drawPixmap(0, 0, w, h, self.frame)
            return
        # Fallback: soft gradient card with the chosen portrait.
        from PyQt6.QtGui import QLinearGradient
        grad = QLinearGradient(0, 0, w, h)
        grad.setColorAt(0.0, QColor(248, 240, 223))
        grad.setColorAt(1.0, QColor(224, 235, 218))
        painter.setPen(Qt.PenStyle.NoPen)
        painter.setBrush(grad)
        painter.drawRoundedRect(QRectF(0, 0, w, h), 14, 14)
        size = 104
        if self.portrait is not None and not self.portrait.isNull():
            pm = self.portrait.scaled(size, size, Qt.AspectRatioMode.KeepAspectRatio,
                                      Qt.TransformationMode.SmoothTransformation)
            painter.drawPixmap((w - pm.width()) // 2, (h - pm.height()) // 2 - 10, pm)
        painter.setPen(QColor(90, 90, 86))
        painter.drawText(QRectF(0, h - 34, w, 24), Qt.AlignmentFlag.AlignCenter,
                         self.name or APP_NAME)
        painter.end()


# --- Slider row -----------------------------------------------------------
def slider_row(label_text: str, unit: str, value: int, lower: int, upper: int,
               callback) -> tuple[QWidget, QSlider, QLabel, QLabel]:
    box = QWidget()
    lay = QVBoxLayout(box)
    lay.setContentsMargins(0, 0, 0, 0)
    lay.setSpacing(6)
    top = QHBoxLayout()
    top.setContentsMargins(0, 0, 0, 0)
    top.setSpacing(4)
    title_lbl = _label(label_text, "sc-row-label")
    top.addWidget(title_lbl, 1)
    value_lbl = QLabel(str(value))
    set_css(value_lbl, "sc-big-value")
    value_lbl.setAlignment(Qt.AlignmentFlag.AlignRight | Qt.AlignmentFlag.AlignBottom)
    value_lbl.setFixedWidth(54)
    unit_lbl = QLabel(unit)
    set_css(unit_lbl, "sc-big-unit")
    unit_lbl.setAlignment(Qt.AlignmentFlag.AlignLeft | Qt.AlignmentFlag.AlignBottom)
    top.addWidget(value_lbl, 0, Qt.AlignmentFlag.AlignBottom)
    top.addWidget(unit_lbl, 0, Qt.AlignmentFlag.AlignBottom)
    lay.addLayout(top)
    slider = QSlider(Qt.Orientation.Horizontal)
    slider.setRange(lower, upper)
    slider.setSingleStep(1)
    slider.setPageStep(max(1, (upper - lower) // 10))
    slider.setValue(value)

    def _on_change(v: int) -> None:
        value_lbl.setText(str(int(v)))
        callback(int(v))

    slider.valueChanged.connect(_on_change)
    lay.addWidget(slider)
    return box, slider, value_lbl, title_lbl


class SettingsWindow(QWidget):
    def __init__(self, path: Path) -> None:
        super().__init__(None)
        set_css(self, "sc-window")
        self.setAttribute(Qt.WidgetAttribute.WA_StyledBackground, True)
        icon = app_icon_path()
        if icon:
            self.setWindowIcon(QIcon(icon))
        self.path = Path(path)
        self.values = dict(DEFAULTS)
        self._loading = False
        self._lang = "en"
        self._own_mtime = None
        self._save_timer = QTimer(self)
        self._save_timer.setSingleShot(True)
        self._save_timer.setInterval(150)
        self._save_timer.timeout.connect(self._flush_save)
        self._notice_timer = QTimer(self)
        self._notice_timer.setSingleShot(True)
        self._notice_timer.setInterval(2600)
        self._icon_buttons: list[QToolButton] = []
        self._tr: list[tuple[QLabel, str]] = []
        self._btn_tr: list[tuple[QPushButton, str]] = []
        self._profiles: dict = {}
        self._profile_slot = PROFILE_SLOTS[0]
        self._seq = 0

        self._load()
        self._load_profiles()
        self._lang = effective_language(self.values["Language"])

        root = QVBoxLayout(self)
        root.setContentsMargins(20, 16, 20, 16)
        root.setSpacing(10)
        root.addWidget(self._build_header())

        self.tabs = QTabWidget()
        self.tabs.setDocumentMode(True)
        self.tabs.addTab(self._build_general_tab(), "")
        self.tabs.addTab(self._build_behaviour_tab(), "")
        self.tabs.addTab(self._build_system_tab(), "")
        root.addWidget(self.tabs, 1)
        root.addWidget(self._build_footer())

        self.setFixedWidth(820)
        self._retranslate()
        self._sync_controls()
        self._fit_height()

        self._poll_timer = QTimer(self)
        self._poll_timer.setInterval(300)
        self._poll_timer.timeout.connect(self._poll_file)
        self._poll_timer.start()

        self._preview_timer = QTimer(self)
        self._preview_timer.setInterval(33)
        self._preview_timer.timeout.connect(self._preview_tick)
        self._preview_timer.start()
        self._last_visible = True

    def _fit_height(self) -> None:
        self.layout().activate()
        pages = [self.tabs.widget(i) for i in range(self.tabs.count())]
        page_h = max((p.sizeHint().height() for p in pages if p is not None), default=480)
        height = (self.header.sizeHint().height() + page_h +
                  self.tabs.tabBar().sizeHint().height() + 130)
        self.setFixedHeight(max(600, min(900, height)))

    # --- Config ------------------------------------------------------------
    def _merge(self, data: dict) -> dict:
        values = dict(DEFAULTS)
        for key, default in DEFAULTS.items():
            value = data.get(key, default)
            if isinstance(default, bool):
                if isinstance(value, bool):
                    values[key] = value
            elif isinstance(default, int):
                if isinstance(value, int) and not isinstance(value, bool):
                    values[key] = value
            elif key == "Language":
                if isinstance(value, str) and (value == "" or value in TEXTS):
                    values[key] = value
            elif isinstance(value, str):
                values[key] = value
        return values

    def _load(self) -> None:
        try:
            data = json.loads(self.path.read_text())
        except (OSError, ValueError):
            return
        if not isinstance(data, dict):
            return
        self.values = self._merge(data)
        self._clamp()

    def _clamp(self) -> None:
        clamp_settings(self.values)

    def _save(self) -> None:
        self._clamp()
        try:
            self.path.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
            tmp = self.path.with_name(f"prefs-{os.getpid()}.tmp")
            tmp.write_text(json.dumps(self.values, indent=2) + "\n")
            os.replace(tmp, self.path)
            try:
                self._own_mtime = self.path.stat().st_mtime_ns
            except OSError:
                self._own_mtime = None
        except OSError as err:
            log_error(f"settings: cannot save {self.path}: {err}")
            print(f"{APP_NAME} settings: cannot save {self.path}: {err}", file=sys.stderr)

    def _flush_save(self) -> None:
        self._save()

    def _changed(self) -> None:
        if self._loading:
            return
        self._save_timer.start()

    def _poll_file(self) -> None:
        if self._save_timer.isActive():
            return
        try:
            stat = self.path.stat()
            if self._own_mtime is not None and stat.st_mtime_ns == self._own_mtime:
                return
            data = json.loads(self.path.read_text())
        except (OSError, ValueError):
            return
        if not isinstance(data, dict):
            return
        other = self._merge(data)
        for key in DEFAULTS:
            if key not in data:
                other[key] = self.values[key]
        if other == self.values:
            return
        self.values = other
        self._clamp()
        self._lang = effective_language(self.values["Language"])
        self._retranslate()
        self._sync_controls()

    # --- Profiles and autostart -------------------------------------------
    def _profiles_path(self) -> Path:
        return self.path.parent / "profiles.json"

    def _load_profiles(self) -> None:
        self._profiles = {}
        try:
            data = json.loads(self._profiles_path().read_text())
            if isinstance(data, dict):
                self._profiles = data
        except (OSError, ValueError):
            pass

    def _profile_data(self, slot: str) -> dict:
        saved = self._profiles.get(slot)
        if isinstance(saved, dict):
            values = self._merge(saved)
            clamp_settings(values)
            return values
        values = dict(DEFAULTS)
        if slot == "work":
            values.update({"Size": 38, "Gap": 20, "Speed": 100, "Toys": False,
                           "Sounds": False, "FreeRoam": False, "HidePointer": False})
        elif slot == "night":
            values.update({"Theme": "dark", "Size": 38, "Speed": 16, "Toys": True,
                           "Sounds": False})
        return values

    def _save_profiles(self) -> None:
        try:
            self._profiles_path().parent.mkdir(parents=True, exist_ok=True, mode=0o700)
            tmp = self._profiles_path().with_name(f"profiles-{os.getpid()}.tmp")
            tmp.write_text(json.dumps(self._profiles, indent=2) + "\n")
            os.replace(tmp, self._profiles_path())
        except OSError as err:
            log_error(f"settings: cannot save profiles: {err}")
            print(f"{APP_NAME} settings: cannot save profiles: {err}", file=sys.stderr)

    def _apply_profile(self) -> None:
        slot = self._profile_slot
        values = self._profile_data(slot)
        self.values = dict(values)
        self._clamp()
        self._lang = effective_language(self.values["Language"])
        self._retranslate()
        self._sync_controls()
        self._save_timer.stop()
        self._save()

    def _save_profile(self) -> None:
        self._clamp()
        self._load_profiles()
        # A profile keeps every setting, including Language and Size.
        self._profiles[self._profile_slot] = dict(self.values)
        self._save_profiles()

    def _delete_profile(self) -> None:
        self._load_profiles()
        if self._profile_slot in self._profiles:
            del self._profiles[self._profile_slot]
            self._save_profiles()

    def _notify(self, text: str) -> None:
        if hasattr(self, "notice_label"):
            self.notice_label.setText(text)
            self.notice_label.setVisible(bool(text))
            self._notice_timer.start()

    def _export_to(self, path: Path) -> bool:
        try:
            self._clamp()
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(json.dumps(self.values, indent=2, ensure_ascii=False) + "\n",
                            encoding="utf-8")
            self._notify(tr(self._lang, "export_done"))
            return True
        except OSError as err:
            log_error(f"settings: cannot export {path}: {err}")
            self._notify(tr(self._lang, "export_failed"))
            return False

    def _import_from(self, path: Path) -> bool:
        try:
            data = json.loads(path.read_text(encoding="utf-8"))
            if not isinstance(data, dict):
                raise ValueError("settings file is not a JSON object")
        except (OSError, ValueError) as err:
            log_error(f"settings: cannot import {path}: {err}")
            self._notify(tr(self._lang, "import_failed"))
            return False
        self.values = self._merge(data)
        self._clamp()
        self._lang = effective_language(self.values["Language"])
        self._retranslate()
        self._sync_controls()
        self._save_timer.stop()
        self._save()
        self._write_autostart(bool(self.values["Autostart"]))
        self._notify(tr(self._lang, "import_done"))
        return True

    def _export_settings(self) -> None:
        path, _ = QFileDialog.getSaveFileName(
            self, tr(self._lang, "export_dialog"),
            str(Path.home() / "animals-cursor-settings.json"), "JSON (*.json)")
        if path:
            if not self._export_to(Path(path)):
                QMessageBox.warning(self, APP_NAME, tr(self._lang, "export_failed"))

    def _import_settings(self) -> None:
        path, _ = QFileDialog.getOpenFileName(
            self, tr(self._lang, "import_dialog"), str(Path.home()), "JSON (*.json)")
        if path:
            if not self._import_from(Path(path)):
                QMessageBox.warning(self, APP_NAME, tr(self._lang, "import_failed"))

    def _write_autostart(self, on: bool) -> None:
        base = os.environ.get("XDG_CONFIG_HOME") or os.path.join(
            os.path.expanduser("~"), ".config")
        path = Path(base) / "autostart" / "animals-cursor.desktop"
        try:
            path.parent.mkdir(parents=True, exist_ok=True)
            text = (
                "[Desktop Entry]\nType=Application\n"
                "Name=Animals cursor for Deepin\n"
                "Comment=Desktop companion\n"
                "Exec=animals-cursor\nTerminal=false\n"
                f"Hidden={'false' if on else 'true'}\n"
                f"X-GNOME-Autostart-enabled={'true' if on else 'false'}\n"
            )
            path.write_text(text)
        except OSError as err:
            log_error(f"settings: cannot write autostart: {err}")
            print(f"{APP_NAME} settings: cannot write autostart: {err}", file=sys.stderr)

    def _test_sound(self) -> None:
        try:
            d = runtime_dir()
            (d / "test-sound").write_text(str(time.time()))
        except OSError:
            pass

    # --- UI builders -------------------------------------------------------
    def _build_header(self) -> QWidget:
        header = QWidget()
        self.header = header
        lay = QHBoxLayout(header)
        lay.setContentsMargins(0, 0, 0, 4)
        lay.setSpacing(16)
        icon = QLabel()
        icon.setAlignment(Qt.AlignmentFlag.AlignCenter)
        path = app_icon_path()
        if path:
            pm = QPixmap(path).scaled(48, 48, Qt.AspectRatioMode.KeepAspectRatio,
                                      Qt.TransformationMode.SmoothTransformation)
            icon.setPixmap(pm)
        lay.addWidget(icon, 0, Qt.AlignmentFlag.AlignVCenter)
        text_lay = QVBoxLayout()
        text_lay.setContentsMargins(0, 0, 0, 0)
        text_lay.setSpacing(2)
        text_lay.addWidget(_label(APP_NAME, "sc-welcome-title"))
        self.header_sub = _label("", "sc-welcome-sub", wrap=True)
        text_lay.addWidget(self.header_sub)
        lay.addLayout(text_lay, 1)
        lang_box = QHBoxLayout()
        lang_box.setContentsMargins(0, 0, 0, 0)
        lang_box.setSpacing(8)
        self.language_caption = _label("", "sc-row-label")
        lang_box.addWidget(self.language_caption, 0, Qt.AlignmentFlag.AlignVCenter)
        self.lang_combo = QComboBox()
        for code, label in LANGS:
            self.lang_combo.addItem(label, code)
        self.lang_combo.setFixedWidth(155)
        self.lang_combo.setCursor(Qt.CursorShape.PointingHandCursor)
        self.lang_combo.currentIndexChanged.connect(self._language_changed)
        lang_box.addWidget(self.lang_combo, 0, Qt.AlignmentFlag.AlignVCenter)
        lay.addLayout(lang_box, 0)
        return header

    def _build_preview_card(self) -> QWidget:
        self.preview_card, lay = _card("")
        self.preview_hint = _label("", "sc-card-subtitle", wrap=True)
        lay.addWidget(self.preview_hint)
        self.preview = PreviewView()
        lay.addWidget(self.preview, 0, Qt.AlignmentFlag.AlignHCenter)
        return self.preview_card

    def _build_general_tab(self) -> QWidget:
        page = QWidget()
        content = QHBoxLayout(page)
        content.setContentsMargins(0, 10, 0, 0)
        content.setSpacing(16)
        left = QWidget()
        left.setFixedWidth(360)
        left_lay = QVBoxLayout(left)
        left_lay.setContentsMargins(0, 0, 0, 0)
        left_lay.setSpacing(12)
        left_lay.addWidget(self._build_preview_card(), 0)
        left_lay.addWidget(self._build_tracking_card(), 0)
        left_lay.addStretch(1)
        content.addWidget(left, 0)
        right = QWidget()
        right_lay = QVBoxLayout(right)
        right_lay.setContentsMargins(0, 0, 0, 0)
        right_lay.setSpacing(12)
        right_lay.addWidget(self._build_animal_card(), 0)
        right_lay.addStretch(1)
        content.addWidget(right, 1)
        return page

    def _build_behaviour_tab(self) -> QWidget:
        page = QWidget()
        content = QHBoxLayout(page)
        content.setContentsMargins(0, 10, 0, 0)
        content.setSpacing(16)
        left = QWidget()
        left.setFixedWidth(420)
        left_lay = QVBoxLayout(left)
        left_lay.setContentsMargins(0, 0, 0, 0)
        left_lay.setSpacing(0)
        self.behaviour_card, lay = _card("")
        self.sleep_title, self.sleep_sub, self.sleep_switch = self._switch_row(
            lay, "NoSleep", checked=not self.values["NoSleep"], invert=True)
        self.still_title, self.still_sub, self.still_switch = self._switch_row(
            lay, "Still")
        self.toys_title, self.toys_sub, self.toys_switch = self._switch_row(
            lay, "Toys")
        self.sounds_title, self.sounds_sub, self.sounds_switch = self._switch_row(
            lay, "Sounds")
        self.scroll_title, self.scroll_sub, self.scroll_switch = self._switch_row(
            lay, "Scroll")
        self.hide_pointer_title, self.hide_pointer_sub, self.hide_pointer_switch = self._switch_row(
            lay, "HidePointer")
        self.typing_title, self.typing_sub, self.typing_switch = self._switch_row(
            lay, "HideTyping")
        self.roam_title, self.roam_sub, self.roam_switch = self._switch_row(
            lay, "FreeRoam")
        self.curious_title, self.curious_sub, self.curious_switch = self._switch_row(
            lay, "Curious")
        self.seasonal_title, self.seasonal_sub, self.seasonal_switch = self._switch_row(
            lay, "Seasonal")
        left_lay.addWidget(self.behaviour_card, 0)
        left_lay.addStretch(1)
        content.addWidget(left, 0)
        right = QWidget()
        right_lay = QVBoxLayout(right)
        right_lay.setContentsMargins(0, 0, 0, 0)
        right_lay.setSpacing(12)
        self.adjust_card, lay = _card("")
        box, self.toy_delay_slider, _, lbl = slider_row(
            "", "s", self.values["ToyDelay"], 3, 60,
            lambda v: self._set_int("ToyDelay", v))
        self.toy_delay_lbl = lbl
        self._tr.append((lbl, "toy_delay"))
        lay.addWidget(box)
        box, self.nap_delay_slider, _, lbl = slider_row(
            "", "s", self.values["NapDelay"], 3, 60,
            lambda v: self._set_int("NapDelay", v))
        self.nap_delay_lbl = lbl
        self._tr.append((lbl, "nap_delay"))
        lay.addWidget(box)
        box, self.roam_walk_slider, _, lbl = slider_row(
            "", "s", self.values["RoamWalk"], 2, 30,
            lambda v: self._set_int("RoamWalk", v))
        self.roam_walk_lbl = lbl
        self._tr.append((lbl, "roam_walk"))
        lay.addWidget(box)
        box, self.wheel_slider, _, lbl = slider_row(
            "", "×", self.values["ScrollSteps"], 1, 5,
            lambda v: self._set_int("ScrollSteps", v))
        self.wheel_label = lbl
        self._tr.append((lbl, "wheel_steps"))
        lay.addWidget(box)
        self.wheel_hint = _label("", "sc-card-subtitle", wrap=True)
        self._tr.append((self.wheel_hint, "wheel_steps_hint"))
        lay.addWidget(self.wheel_hint)
        box, self.volume_slider, _, lbl = slider_row(
            "", "%", self.values["Volume"], 0, 100,
            lambda v: self._set_int("Volume", v))
        self.volume_lbl = lbl
        self._tr.append((lbl, "volume"))
        lay.addWidget(box)
        self.test_sound_btn = QPushButton("")
        self.test_sound_btn.clicked.connect(self._test_sound)
        lay.addWidget(self.test_sound_btn, 0, Qt.AlignmentFlag.AlignLeft)
        box, self.roam_size_slider, _, lbl = slider_row(
            "", "px", self.values["RoamSize"], 32, 116,
            lambda v: self._set_int("RoamSize", v))
        self.roam_size_box = box
        self._tr.append((lbl, "roam_size"))
        lay.addWidget(box)
        right_lay.addWidget(self.adjust_card, 0)
        right_lay.addStretch(1)
        content.addWidget(right, 1)
        return page

    def _combo_row(self, lay, title_key: str, combo: QComboBox) -> QComboBox:
        lbl = _label("", "sc-row-label")
        self._tr.append((lbl, title_key))
        lay.addWidget(lbl)
        combo.setCursor(Qt.CursorShape.PointingHandCursor)
        combo.setMinimumHeight(30)
        lay.addWidget(combo)
        return combo

    def _build_system_tab(self) -> QWidget:
        page = QWidget()
        content = QHBoxLayout(page)
        content.setContentsMargins(0, 10, 0, 0)
        content.setSpacing(16)
        left = QWidget()
        left_lay = QVBoxLayout(left)
        left_lay.setContentsMargins(0, 0, 0, 0)
        left_lay.setSpacing(0)
        self.system_card, lay = _card("")
        self.second_combo = QComboBox()
        self.second_combo.currentIndexChanged.connect(
            lambda _i: self._set_combo_value("SecondCoat", self.second_combo))
        self._combo_row(lay, "second_title", self.second_combo)
        self.screen_combo = QComboBox()
        self.screen_combo.currentIndexChanged.connect(
            lambda _i: self._set_combo_value("Screen", self.screen_combo))
        self._combo_row(lay, "screen_title", self.screen_combo)
        self.roam_zone_combo = QComboBox()
        self.roam_zone_combo.currentIndexChanged.connect(
            lambda _i: self._set_combo_value("RoamZone", self.roam_zone_combo))
        self._combo_row(lay, "roam_zone_title", self.roam_zone_combo)
        self.theme_combo = QComboBox()
        self.theme_combo.currentIndexChanged.connect(
            lambda _i: self._set_combo_value("Theme", self.theme_combo))
        self._combo_row(lay, "theme_title", self.theme_combo)
        self.coat_theme_combo = QComboBox()
        self.coat_theme_combo.currentIndexChanged.connect(
            lambda _i: self._set_combo_value("CoatTheme", self.coat_theme_combo))
        self._combo_row(lay, "coat_theme_title", self.coat_theme_combo)
        lay.addSpacing(4)
        self.fullscreen_title, self.fullscreen_sub, self.fullscreen_switch = self._switch_row(
            lay, "HideFullscreen")
        self.present_title, self.present_sub, self.present_switch = self._switch_row(
            lay, "PresentMode")
        self.autostart_title, self.autostart_sub, self.autostart_switch = self._switch_row(
            lay, "Autostart")
        left_lay.addWidget(self.system_card, 0)
        left_lay.addStretch(1)
        content.addWidget(left, 1)
        right = QWidget()
        right_lay = QVBoxLayout(right)
        right_lay.setContentsMargins(0, 0, 0, 0)
        right_lay.setSpacing(12)
        self.profiles_card, pl = _card("")
        self.profile_combo = QComboBox()
        self.profile_combo.setCursor(Qt.CursorShape.PointingHandCursor)
        self.profile_combo.currentIndexChanged.connect(self._profile_changed)
        pl.addWidget(self.profile_combo)
        row = QHBoxLayout()
        row.setSpacing(8)
        self.profile_apply_btn = QPushButton("")
        self.profile_apply_btn.clicked.connect(self._apply_profile)
        self.profile_save_btn = QPushButton("")
        self.profile_save_btn.clicked.connect(self._save_profile)
        self.profile_delete_btn = QPushButton("")
        self.profile_delete_btn.clicked.connect(self._delete_profile)
        row.addWidget(self.profile_apply_btn)
        row.addWidget(self.profile_save_btn)
        row.addWidget(self.profile_delete_btn)
        row.addStretch(1)
        pl.addLayout(row)
        backup_lbl = _label("", "sc-row-label")
        self._tr.append((backup_lbl, "backup_title"))
        pl.addWidget(backup_lbl)
        backup_row = QHBoxLayout()
        backup_row.setSpacing(8)
        self.export_btn = QPushButton("")
        self.export_btn.clicked.connect(self._export_settings)
        self.import_btn = QPushButton("")
        self.import_btn.clicked.connect(self._import_settings)
        backup_row.addWidget(self.export_btn)
        backup_row.addWidget(self.import_btn)
        backup_row.addStretch(1)
        pl.addLayout(backup_row)
        right_lay.addWidget(self.profiles_card, 0)
        self.pointer_card, lay = _card("")
        self.marker_style_combo = QComboBox()
        self.marker_style_combo.currentIndexChanged.connect(
            lambda _i: self._set_combo_value("PointerMark", self.marker_style_combo))
        self._combo_row(lay, "marker_style", self.marker_style_combo)
        box, self.marker_size_slider, _, lbl = slider_row(
            "", "px", self.values["PointerMarkSize"], 6, 32,
            lambda v: self._set_int("PointerMarkSize", v))
        self.marker_size_box = box
        self.marker_size_label = lbl
        self._tr.append((lbl, "marker_size"))
        lay.addWidget(box)
        self.marker_color_combo = QComboBox()
        self.marker_color_combo.currentIndexChanged.connect(
            lambda _i: self._set_combo_value("PointerMarkColor", self.marker_color_combo))
        self._combo_row(lay, "marker_color", self.marker_color_combo)
        lay.addSpacing(4)
        self.shortcut_enable_title, self.shortcut_enable_sub, self.shortcut_switch = self._switch_row(
            lay, "ShortcutEnabled")
        self.shortcut_label = _label("", "sc-row-label")
        self._tr.append((self.shortcut_label, "shortcut_title"))
        lay.addWidget(self.shortcut_label)
        self.shortcut_edit = QKeySequenceEdit()
        self.shortcut_edit.keySequenceChanged.connect(self._shortcut_changed)
        lay.addWidget(self.shortcut_edit)
        right_lay.addWidget(self.pointer_card, 0)
        right_lay.addStretch(1)
        content.addWidget(right, 1)
        return page

    def _shortcut_changed(self, seq) -> None:
        if self._loading:
            return
        text = seq.toString(QKeySequence.SequenceFormat.PortableText)
        if not valid_shortcut(text):
            self._notify(tr(self._lang, "shortcut_invalid"))
            return
        self.values["Shortcut"] = text
        self._changed()

    def _switch_row(self, lay, key: str, checked: bool = False, invert: bool = False):
        row = QHBoxLayout()
        row.setContentsMargins(0, 0, 0, 0)
        row.setSpacing(12)
        text_lay = QVBoxLayout()
        text_lay.setContentsMargins(0, 0, 0, 0)
        text_lay.setSpacing(2)
        title_lbl = _label("", "sc-card-title")
        sub_lbl = _label("", "sc-card-subtitle", wrap=True)
        sub_lbl.setMinimumHeight(sub_lbl.fontMetrics().lineSpacing() * 2)
        text_lay.addWidget(title_lbl)
        text_lay.addWidget(sub_lbl)
        row.addLayout(text_lay, 1)
        switch = Switch(checked)
        switch.toggled.connect(lambda on, k=key, inv=invert: self._set_bool(k, on, inv))
        row.addWidget(switch, 0, Qt.AlignmentFlag.AlignVCenter)
        lay.addLayout(row)
        keymap = {
            "NoSleep": ("sleep_title", "sleep_sub"),
            "Still": ("still_title", "still_sub"),
            "Toys": ("toys_title", "toys_sub"),
            "Sounds": ("sounds_title", "sounds_sub"),
            "Scroll": ("scroll_title", "scroll_sub"),
            "HidePointer": ("hide_pointer_title", "hide_pointer_sub"),
            "HideTyping": ("typing_title", "typing_sub"),
            "ShortcutEnabled": ("shortcut_enable_title", "shortcut_enable_sub"),
            "FreeRoam": ("roam_title", "roam_sub"),
            "Curious": ("curious_title", "curious_sub"),
            "Seasonal": ("seasonal_title", "seasonal_sub"),
            "HideFullscreen": ("fullscreen_title", "fullscreen_sub"),
            "PresentMode": ("present_title", "present_sub"),
            "Autostart": ("autostart_title", "autostart_sub"),
        }
        tk, sk = keymap[key]
        self._tr.append((title_lbl, tk))
        self._tr.append((sub_lbl, sk))
        return title_lbl, sub_lbl, switch

    def _set_bool(self, key: str, on: bool, invert: bool) -> None:
        if self._loading:
            return
        value = (not on) if invert else on
        self.values[key] = value
        if key == "Autostart":
            self._write_autostart(bool(on))
            self._notify(tr(self._lang, "autostart_on" if on else "autostart_off"))
        if key == "FreeRoam":
            self.roam_size_box.setVisible(self.values["FreeRoam"])
            self._fit_height()
        self._changed()

    def _set_combo_value(self, key: str, combo: QComboBox) -> None:
        if self._loading:
            return
        self.values[key] = combo.currentData()
        self._changed()

    def _profile_changed(self, index: int) -> None:
        data = self.profile_combo.itemData(index)
        if data in PROFILE_SLOTS:
            self._profile_slot = data

    def _set_int(self, key: str, value: int) -> None:
        if self._loading:
            return
        self.values[key] = int(value)
        self._changed()

    def _build_animal_card(self) -> QWidget:
        self.animal_card, lay = _card("")
        head = QHBoxLayout()
        head.setContentsMargins(0, 0, 0, 0)
        self.choose_label = _label("", "sc-row-label")
        head.addWidget(self.choose_label, 1)
        self.animal_value = _label("", "sc-value")
        self.animal_value.setAlignment(Qt.AlignmentFlag.AlignRight)
        head.addWidget(self.animal_value, 0)
        lay.addLayout(head)
        grid = QGridLayout()
        grid.setContentsMargins(0, 0, 0, 0)
        grid.setSpacing(2)
        cols = 8
        for i in range(len(NAMES)):
            btn = QToolButton()
            btn.setToolButtonStyle(Qt.ToolButtonStyle.ToolButtonIconOnly)
            btn.setIconSize(QSize(32, 32))
            btn.setFixedSize(44, 44)
            btn.setCursor(Qt.CursorShape.PointingHandCursor)
            btn.setCheckable(False)
            btn.setAutoRaise(True)
            set_css(btn, "sc-icon-choice")
            btn.setProperty("selected", False)
            path = icon_path(i)
            if path:
                btn.setIcon(QIcon(path))
            else:
                btn.setText("?")
            btn.clicked.connect(lambda _c=False, idx=i: self._choose_animal(idx))
            grid.addWidget(btn, i // cols, i % cols)
            self._icon_buttons.append(btn)
        lay.addLayout(grid)
        return self.animal_card

    def _choose_animal(self, index: int) -> None:
        if not (0 <= index < len(NAMES)):
            return
        self.values["Coat"] = index
        self._changed()
        self._sync_controls()

    def _build_tracking_card(self) -> QWidget:
        self.tracking_card, lay = _card("")
        box, self.size_slider, _, self.size_label = slider_row(
            "", "px", self.values["Size"], 32, 116,
            lambda v: self._set_int("Size", v))
        lay.addWidget(box)
        box, self.gap_slider, _, self.gap_label = slider_row(
            "", "px", self.values["Gap"], 0, 32,
            lambda v: self._set_int("Gap", v))
        lay.addWidget(box)
        box, self.speed_slider, _, self.speed_label = slider_row(
            "", "%", self.values["Speed"], 0, 100,
            lambda v: self._set_int("Speed", v))
        lay.addWidget(box)
        return self.tracking_card

    def _build_footer(self) -> QWidget:
        footer = QWidget()
        lay = QHBoxLayout(footer)
        lay.setContentsMargins(0, 4, 0, 0)
        lay.setSpacing(8)
        self.about_btn = QPushButton("")
        self.about_btn.clicked.connect(self._show_about)
        lay.addWidget(self.about_btn)
        self.reset_btn = QPushButton("")
        self.reset_btn.clicked.connect(self._reset_defaults)
        lay.addWidget(self.reset_btn)
        lay.addStretch(1)
        self.notice_label = _label("", "sc-card-subtitle")
        self.notice_label.setVisible(False)
        self._notice_timer.timeout.connect(lambda: self.notice_label.setVisible(False))
        lay.addWidget(self.notice_label, 0, Qt.AlignmentFlag.AlignVCenter)
        self.close_btn = QPushButton("")
        self.close_btn.setDefault(True)
        self.close_btn.clicked.connect(self.close)
        lay.addWidget(self.close_btn)
        return footer

    def _reset_defaults(self) -> None:
        self.values = dict(DEFAULTS)
        self._lang = effective_language(self.values["Language"])
        self._retranslate()
        self._sync_controls()
        self._save_timer.stop()
        self._save()

    def _language_changed(self, index: int) -> None:
        if self._loading or not (0 <= index < len(LANGS)):
            return
        code = LANGS[index][0]
        self.values["Language"] = code
        self._lang = effective_language(code)
        self._changed()
        self._retranslate()
        self._sync_controls()

    def _fill_combo(self, combo: QComboBox, items: list[tuple[object, str]], value) -> None:
        combo.blockSignals(True)
        combo.clear()
        for data, label in items:
            combo.addItem(label, data)
        idx = combo.findData(value)
        combo.setCurrentIndex(idx if idx >= 0 else 0)
        combo.blockSignals(False)

    def _retranslate(self) -> None:
        if not hasattr(self, "lang_combo"):
            return
        lang = self._lang
        self.setWindowTitle(APP_NAME + " — " + tr(lang, "settings"))
        self.header_sub.setText(tr(lang, "subtitle"))
        self.language_caption.setText(tr(lang, "language"))
        self.lang_combo.setToolTip(tr(lang, "language_tip"))
        self.lang_combo.setItemText(0, tr(lang, "auto_language"))
        self.tabs.setTabText(0, tr(lang, "companion_tab"))
        self.tabs.setTabText(1, tr(lang, "behaviour_title"))
        self.tabs.setTabText(2, tr(lang, "system_title"))
        self.preview_card.setTitle(tr(lang, "preview_title"))
        self.preview_hint.setText(tr(lang, "preview_hint"))
        self.behaviour_card.setTitle(tr(lang, "behaviour_title"))
        self.adjust_card.setTitle(tr(lang, "adjust_title"))
        self.system_card.setTitle(tr(lang, "system_title"))
        self.profiles_card.setTitle(tr(lang, "profiles_title"))
        for lbl, key in self._tr:
            lbl.setText(tr(lang, key))
        self.test_sound_btn.setText(tr(lang, "test_sound"))
        self.test_sound_btn.setToolTip(tr(lang, "test_sound_tip"))
        self.profile_apply_btn.setText(tr(lang, "profile_apply"))
        self.profile_save_btn.setText(tr(lang, "profile_save"))
        self.profile_delete_btn.setText(tr(lang, "profile_delete"))
        self.export_btn.setText(tr(lang, "export"))
        self.import_btn.setText(tr(lang, "import"))
        self.animal_card.setTitle(tr(lang, "animal_title"))
        self.choose_label.setText(tr(lang, "choose_animal"))
        self.tracking_card.setTitle(tr(lang, "tracking_title"))
        self.size_label.setText(tr(lang, "size"))
        self.gap_label.setText(tr(lang, "gap"))
        self.speed_label.setText(tr(lang, "speed"))
        self.about_btn.setText(tr(lang, "about"))
        self.about_btn.setToolTip(tr(lang, "about_tip"))
        self.reset_btn.setText(tr(lang, "reset"))
        self.reset_btn.setToolTip(tr(lang, "reset_tip"))
        self.close_btn.setText(tr(lang, "close"))
        for i, btn in enumerate(self._icon_buttons):
            btn.setToolTip(animal_name(lang, i))
        second_items = [(-1, tr(lang, "none"))] + [
            (i, animal_name(lang, i)) for i in range(len(NAMES))]
        self._fill_combo(self.second_combo, second_items, self.values["SecondCoat"])
        screen_items = [(-1, tr(lang, "screen_auto"))] + [
            (i, tr(lang, "screen_n") % (i + 1)) for i in range(8)]
        self._fill_combo(self.screen_combo, screen_items, self.values["Screen"])
        self.screen_combo.setToolTip(tr(lang, "screen_tip"))
        self.roam_zone_combo.setToolTip(tr(lang, "roam_zone_tip"))
        zone_items = [("", tr(lang, "roam_zone_whole")), ("left", tr(lang, "roam_zone_left")),
                      ("right", tr(lang, "roam_zone_right")), ("top", tr(lang, "roam_zone_top")),
                      ("bottom", tr(lang, "roam_zone_bottom")), ("center", tr(lang, "roam_zone_center"))]
        self._fill_combo(self.roam_zone_combo, zone_items, self.values["RoamZone"])
        theme_items = [("", tr(lang, "theme_auto")), ("light", tr(lang, "theme_light")),
                       ("dark", tr(lang, "theme_dark"))]
        self._fill_combo(self.theme_combo, theme_items, self.values["Theme"])
        coat_items = [("", tr(lang, "coat_theme_none")), ("warm", tr(lang, "coat_theme_warm")),
                      ("cool", tr(lang, "coat_theme_cool")), ("pastel", tr(lang, "coat_theme_pastel")),
                      ("mono", tr(lang, "coat_theme_mono"))]
        self._fill_combo(self.coat_theme_combo, coat_items, self.values["CoatTheme"])
        profile_items = [(slot, tr(lang, "profile_" + slot)) for slot in PROFILE_SLOTS]
        self._fill_combo(self.profile_combo, profile_items, self._profile_slot)
        self.pointer_card.setTitle(tr(lang, "marker_title"))
        mark_items = [("", tr(lang, "marker_auto")), ("off", tr(lang, "marker_off")),
                      ("dot", tr(lang, "marker_dot")), ("ring", tr(lang, "marker_ring")),
                      ("paw", tr(lang, "marker_paw"))]
        self._fill_combo(self.marker_style_combo, mark_items, self.values["PointerMark"])
        color_items = [(hexv, tr(lang, "color_" + name)) for hexv, name in zip(
            MARKER_COLORS, ["pink", "yellow", "cyan", "white", "black"])]
        if self.values["PointerMarkColor"] not in MARKER_COLORS:
            color_items.append((self.values["PointerMarkColor"], self.values["PointerMarkColor"]))
        self._fill_combo(self.marker_color_combo, color_items, self.values["PointerMarkColor"])
        self.shortcut_edit.setToolTip(tr(lang, "shortcut_tip"))
        self._loading = True
        try:
            stored = self.values["Language"]
            if stored not in [code for code, _ in LANGS]:
                stored = ""
            idx = [code for code, _ in LANGS].index(stored)
            if self.lang_combo.currentIndex() != idx:
                self.lang_combo.setCurrentIndex(idx)
        finally:
            self._loading = False
        coat = self.values["Coat"]
        self.animal_value.setText(animal_name(lang, coat))
        self.preview.set_name(animal_name(lang, coat))

    def _sync_controls(self) -> None:
        self._loading = True
        try:
            coat = self.values["Coat"]
            for i, btn in enumerate(self._icon_buttons):
                selected = i == coat
                if btn.property("selected") != selected:
                    btn.setProperty("selected", bool(selected))
                    _repolish(btn)
            self.animal_value.setText(animal_name(self._lang, coat))
            self.size_slider.setValue(self.values["Size"])
            self.roam_size_slider.setValue(self.values["RoamSize"])
            self.gap_slider.setValue(self.values["Gap"])
            self.speed_slider.setValue(self.values["Speed"])
            self.toy_delay_slider.setValue(self.values["ToyDelay"])
            self.nap_delay_slider.setValue(self.values["NapDelay"])
            self.roam_walk_slider.setValue(self.values["RoamWalk"])
            self.wheel_slider.setValue(self.values["ScrollSteps"])
            self.volume_slider.setValue(self.values["Volume"])
            self.sleep_switch.setChecked(not self.values["NoSleep"])
            self.still_switch.setChecked(self.values["Still"])
            self.toys_switch.setChecked(self.values["Toys"])
            self.sounds_switch.setChecked(self.values["Sounds"])
            self.scroll_switch.setChecked(self.values["Scroll"])
            self.hide_pointer_switch.setChecked(self.values["HidePointer"])
            self.typing_switch.setChecked(self.values["HideTyping"])
            self.shortcut_switch.setChecked(self.values["ShortcutEnabled"])
            self.marker_size_slider.setValue(self.values["PointerMarkSize"])
            self.shortcut_edit.blockSignals(True)
            self.shortcut_edit.setKeySequence(QKeySequence.fromString(
                self.values["Shortcut"], QKeySequence.SequenceFormat.PortableText))
            self.shortcut_edit.blockSignals(False)
            self.roam_switch.setChecked(self.values["FreeRoam"])
            self.curious_switch.setChecked(self.values["Curious"])
            self.seasonal_switch.setChecked(self.values["Seasonal"])
            self.roam_size_box.setVisible(self.values["FreeRoam"])
            self.fullscreen_switch.setChecked(self.values["HideFullscreen"])
            self.present_switch.setChecked(self.values["PresentMode"])
            self.autostart_switch.setChecked(self.values["Autostart"])
            for combo, value in ((self.second_combo, self.values["SecondCoat"]),
                                 (self.screen_combo, self.values["Screen"]),
                                 (self.roam_zone_combo, self.values["RoamZone"]),
                                 (self.theme_combo, self.values["Theme"]),
                                 (self.coat_theme_combo, self.values["CoatTheme"]),
                                 (self.marker_style_combo, self.values["PointerMark"]),
                                 (self.marker_color_combo, self.values["PointerMarkColor"]),
                                 (self.profile_combo, self._profile_slot)):
                idx = combo.findData(value)
                if idx >= 0 and combo.currentIndex() != idx:
                    combo.setCurrentIndex(idx)
            self.preview.set_portrait(icon_path(coat), animal_name(self._lang, coat))
        finally:
            self._loading = False
        self._fit_height()

    def _show_about(self) -> None:
        show_about_dialog(self, self._lang)

    # --- Live preview ------------------------------------------------------
    def _preview_tick(self) -> None:
        dpr = self.preview.devicePixelRatioF() or 1.0
        pw = max(16, int(self.preview.width() * dpr))
        ph = max(16, int(self.preview.height() * dpr))
        req_path = runtime_dir() / "preview-req.json"
        if not self.isVisible():
            if self._last_visible:
                self._last_visible = False
                try:
                    req_path.write_text(json.dumps({"on": False}))
                except OSError:
                    pass
                self.preview.set_frame(None)
            return
        self._last_visible = True
        self._seq += 1
        x = y = -1
        if self.preview.mouse.x() >= 0:
            x = int(self.preview.mouse.x() * dpr)
            y = int(self.preview.mouse.y() * dpr)
        req = {"on": True, "w": pw, "h": ph, "x": x, "y": y,
               "buttons": self.preview.buttons, "scale": dpr, "seq": self._seq}
        tmp = req_path.with_name("preview-req.tmp")
        try:
            tmp.write_text(json.dumps(req))
            os.replace(tmp, req_path)
        except OSError:
            return
        d = runtime_dir()
        meta_path, frame_path = d / "meta.json", d / "frame.rgba"
        try:
            fresh = time.time() - meta_path.stat().st_mtime < 0.6
            meta = json.loads(meta_path.read_text()) if fresh else None
            if meta and meta.get("w") == pw and meta.get("h") == ph:
                raw = frame_path.read_bytes()
                if len(raw) == pw * ph * 4:
                    image = QImage(raw, pw, ph, pw * 4, QImage.Format.Format_RGBA8888_Premultiplied).copy()
                    self.preview.set_frame(image)
                    return
        except (OSError, ValueError):
            pass
        self.preview.set_frame(None)


# --- About dialog (same layout as Roundo) ----------------------------------
def show_about_dialog(parent: Optional[QWidget], lang: str) -> QDialog:
    dialog = QDialog(parent)
    set_css(dialog, "sc-window")
    dialog.setWindowTitle(tr(lang, "about_title"))
    dialog.setModal(True)
    dialog.setFixedWidth(490)
    icon = app_icon_path()
    if icon:
        dialog.setWindowIcon(QIcon(icon))

    outer = QVBoxLayout(dialog)
    outer.setContentsMargins(16, 16, 16, 16)
    outer.setSpacing(0)

    panel = QGroupBox()
    panel_lay = QVBoxLayout(panel)
    panel_lay.setContentsMargins(16, 16, 16, 16)
    panel_lay.setSpacing(10)
    outer.addWidget(panel)

    icon_label = QLabel()
    icon_label.setAlignment(Qt.AlignmentFlag.AlignCenter)
    if icon:
        pm = QPixmap(icon).scaled(96, 96, Qt.AspectRatioMode.KeepAspectRatio,
                                  Qt.TransformationMode.SmoothTransformation)
        icon_label.setPixmap(pm)
    panel_lay.addWidget(icon_label, 0, Qt.AlignmentFlag.AlignHCenter)

    name_label = QLabel(f"<b>{APP_NAME}</b>")
    set_css(name_label, "sc-welcome-title")
    name_label.setAlignment(Qt.AlignmentFlag.AlignCenter)
    panel_lay.addWidget(name_label)

    version_label = QLabel(APP_VERSION)
    set_css(version_label, "sc-value")
    version_label.setAlignment(Qt.AlignmentFlag.AlignCenter)
    panel_lay.addWidget(version_label)

    desc_text = tr(lang, "about_desc")
    desc_label = QLabel(desc_text)
    desc_label.setWordWrap(True)
    desc_label.setAlignment(Qt.AlignmentFlag.AlignCenter)
    metrics = desc_label.fontMetrics()
    bounds = metrics.boundingRect(QRect(0, 0, 330, 1000), int(Qt.TextFlag.TextWordWrap), desc_text)
    desc_label.setFixedSize(330, max(bounds.height(), metrics.lineSpacing()))
    panel_lay.addWidget(desc_label, 0, Qt.AlignmentFlag.AlignHCenter)

    based_label = QLabel(
        f'{tr(lang, "about_based_pre")} <a href="{UPSTREAM_URL}">{tr(lang, "about_link")}</a> '
        f'{tr(lang, "about_based_post")}'
    )
    based_label.setTextFormat(Qt.TextFormat.RichText)
    based_label.setOpenExternalLinks(True)
    based_label.setWordWrap(True)
    based_label.setAlignment(Qt.AlignmentFlag.AlignCenter)
    based_label.setFixedWidth(410)
    panel_lay.addWidget(based_label, 0, Qt.AlignmentFlag.AlignHCenter)

    source_label = QLabel(
        f'{tr(lang, "about_source")} <a href="{SOURCE_URL}">github.com/coatimundiapps/Animals_for_Deepin</a>'
    )
    source_label.setTextFormat(Qt.TextFormat.RichText)
    source_label.setOpenExternalLinks(True)
    source_label.setAlignment(Qt.AlignmentFlag.AlignCenter)
    panel_lay.addWidget(source_label, 0, Qt.AlignmentFlag.AlignHCenter)

    footer = QHBoxLayout()
    footer.setContentsMargins(0, 12, 0, 0)
    footer.setSpacing(12)
    outer.addLayout(footer)
    close_btn = QPushButton(tr(lang, "close"))
    close_btn.setDefault(True)
    close_btn.setMinimumWidth(close_btn.fontMetrics().horizontalAdvance(tr(lang, "close")) + 48)
    close_btn.clicked.connect(lambda *_: dialog.accept())
    spacer = QWidget()
    spacer.setFixedWidth(close_btn.minimumWidth())
    footer.addWidget(spacer)
    footer.addStretch(1)
    footer.addWidget(close_btn, 0, Qt.AlignmentFlag.AlignBottom)

    layout = dialog.layout()
    layout.activate()
    height = layout.totalHeightForWidth(490) if layout.hasHeightForWidth() else dialog.sizeHint().height()
    dialog.setFixedSize(490, max(height, dialog.sizeHint().height()))
    dialog.show()
    return dialog


def theme_dark(theme: str) -> bool:
    if theme == "dark":
        return True
    if theme == "light":
        return False
    return get_dark()


class AppController:
    def __init__(self, app: QApplication) -> None:
        self.app = app
        self.window = SettingsWindow(ARGS.config)
        self.dark = theme_dark(self.window.values.get("Theme", ""))
        self.accent = get_accent()
        self._apply()
        self.timer = QTimer(app)
        self.timer.setInterval(2000)
        self.timer.timeout.connect(self._poll_theme)
        self.timer.start()

    def _apply(self) -> None:
        apply_palette(self.app, self.dark, self.accent)
        base_px = font_px(self.app)
        self.app.setStyleSheet(get_css(self.accent, self.dark, base_px))

    def _poll_theme(self) -> None:
        dark = theme_dark(self.window.values.get("Theme", ""))
        accent = get_accent()
        if dark != self.dark or accent != self.accent:
            self.dark, self.accent = dark, accent
            self._apply()


def apply_palette(app: QApplication, dark: bool, accent: str) -> None:
    app.setPalette(build_palette(dark, accent))


def font_px(app: QApplication) -> float:
    font = app.font()
    size = font.pointSizeF()
    if size <= 0:
        size = 10.0
    return round(size * 96.0 / 72.0, 1)


def main() -> int:
    global ARGS
    parser = argparse.ArgumentParser(description=APP_NAME + " settings")
    parser.add_argument("--config", default=str(config_path()))
    parser.add_argument("--screenshot", help="render the window to a PNG and exit")
    ARGS = parser.parse_args()

    os.environ.setdefault("QT_QPA_PLATFORMTHEME", "deepin")
    qt_app = QApplication(sys.argv[:1])
    qt_app.setApplicationName(APP_NAME)
    # Leave the display name empty: Qt appends it to every window title,
    # which repeated the application name in the settings window.
    qt_app.setApplicationDisplayName("")
    qt_app.setDesktopFileName(APP_ID)
    if qt_app.setStyle("chameleon") is None:
        qt_app.setStyle("Fusion")
    controller = AppController(qt_app)
    controller.window.show()
    if ARGS.screenshot:
        def shot() -> None:
            controller.window.grab().save(ARGS.screenshot)
            qt_app.quit()
        QTimer.singleShot(400, shot)
    return qt_app.exec()


if __name__ == "__main__":
    sys.exit(main())
