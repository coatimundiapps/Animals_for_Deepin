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
import sys
import time
from pathlib import Path
from typing import Optional

try:
    from PyQt6.QtCore import (
        QPoint, QPropertyAnimation, QRect, QRectF, QSize, Qt, QTimer, pyqtProperty,
    )
    from PyQt6.QtGui import (
        QColor, QFont, QIcon, QImage, QPainter, QPalette, QPen, QPixmap,
    )
    from PyQt6.QtWidgets import (
        QAbstractButton, QApplication, QComboBox, QDialog, QFrame, QGridLayout,
        QGroupBox, QHBoxLayout, QLabel, QPushButton, QSizePolicy, QSlider,
        QToolButton, QVBoxLayout, QWidget,
    )
except ImportError:
    sys.exit("PyQt6 is missing. Install it with: sudo apt install python3-pyqt6")

APP_NAME = "Animals cursor for Deepin"
APP_VERSION = "1.0.0"
APP_ID = "animals-cursor"
UPSTREAM_URL = "https://github.com/danielc852/cat-cursor"
SOURCE_URL = "https://github.com/coatimundiapps/Animals_for_Deepin"
SCRIPT_DIR = Path(__file__).resolve().parent

LANGS = [
    ("en", "English"), ("de", "Deutsch"), ("es", "Español"), ("fr", "Français"),
    ("ja", "日本語"), ("pt", "Português"), ("th", "ไทย"), ("zh", "中文"),
]
LANG_CODES = [code for code, _ in LANGS]

DEFAULT_COAT = 0  # Coati
DEFAULTS = {"Coat": DEFAULT_COAT, "Size": 56, "Gap": 8, "Speed": 64,
            "NoSleep": False, "Still": False, "Toys": True, "Sounds": False,
            "HidePointer": False, "Language": ""}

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
        "sleep_sub": "The companion naps after seven seconds without movement.",
        "still_title": "Reduce motion",
        "still_sub": "Keep the animal still while it follows the pointer.",
        "toys_title": "Play when idle",
        "toys_sub": "A yarn ball appears after ten seconds without pointer movement.",
        "sounds_title": "Quiet sounds",
        "sounds_sub": "Soft tones on click and when the toy appears.",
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
    },
    "de": {
        "settings": "Einstellungen",
        "subtitle": "Tiere folgen deinem Zeiger auf dem Deepin-Desktop",
        "preview_title": "Vorschau",
        "preview_hint": "Bewege den Zeiger in die Vorschau und klicke oder ziehe.",
        "behaviour_title": "Verhalten",
        "sleep_title": "Bei Inaktivität schlafen",
        "sleep_sub": "Der Begleiter schläft nach sieben Sekunden ohne Bewegung.",
        "still_title": "Bewegung reduzieren",
        "still_sub": "Das Tier bleibt still, während es dem Zeiger folgt.",
        "toys_title": "Spielen bei Ruhe",
        "toys_sub": "Nach zehn Sekunden ohne Zeigerbewegung erscheint ein Wollknäuel.",
        "sounds_title": "Leise Töne",
        "sounds_sub": "Sanfte Töne bei Klick und wenn das Spielzeug erscheint.",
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
    },
    "es": {
        "settings": "Configuración",
        "subtitle": "Los animales siguen tu puntero en el escritorio Deepin",
        "preview_title": "Vista previa",
        "preview_hint": "Mueve el puntero dentro de la vista previa y haz clic o arrastra.",
        "behaviour_title": "Comportamiento",
        "sleep_title": "Dormir en reposo",
        "sleep_sub": "El compañero duerme después de siete segundos sin movimiento.",
        "still_title": "Reducir movimiento",
        "still_sub": "Mantiene al animal quieto mientras sigue el puntero.",
        "toys_title": "Jugar en reposo",
        "toys_sub": "Aparece una bola de lana tras diez segundos sin mover el puntero.",
        "sounds_title": "Sonidos suaves",
        "sounds_sub": "Tonos suaves al hacer clic y cuando aparece el juguete.",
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
    },
    "fr": {
        "settings": "Réglages",
        "subtitle": "Les animaux suivent votre pointeur sur le bureau Deepin",
        "preview_title": "Aperçu",
        "preview_hint": "Déplacez le pointeur dans l'aperçu et cliquez ou glissez.",
        "behaviour_title": "Comportement",
        "sleep_title": "Dormir au repos",
        "sleep_sub": "Le compagnon s'endort après sept secondes sans mouvement.",
        "still_title": "Réduire les mouvements",
        "still_sub": "Garde l'animal immobile pendant qu'il suit le pointeur.",
        "toys_title": "Jouer au repos",
        "toys_sub": "Une pelote de laine apparaît après dix secondes sans mouvement du pointeur.",
        "sounds_title": "Sons discrets",
        "sounds_sub": "Tonalités douces au clic et quand le jouet apparaît.",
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
    },
    "ja": {
        "settings": "設定",
        "subtitle": "Deepin デスクトップで動物がポインターを追いかけます",
        "preview_title": "プレビュー",
        "preview_hint": "プレビュー内でポインターを動かし、クリックまたはドラッグしてください。",
        "behaviour_title": "動作",
        "sleep_title": "アイドル時に眠る",
        "sleep_sub": "7秒間動きがないと仲間は眠ります。",
        "still_title": "動きを減らす",
        "still_sub": "ポインターを追う間、動物を静止させます。",
        "toys_title": "静止時に遊ぶ",
        "toys_sub": "ポインターが10秒動かないと毛糸玉が現れます。",
        "sounds_title": "控えめな音",
        "sounds_sub": "クリック時とおもちゃが出るときに柔らかい音が鳴ります。",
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
    },
    "pt": {
        "settings": "Configurações",
        "subtitle": "Os animais seguem o ponteiro na área de trabalho Deepin",
        "preview_title": "Pré-visualização",
        "preview_hint": "Mova o ponteiro na pré-visualização e clique ou arraste.",
        "behaviour_title": "Comportamento",
        "sleep_title": "Dormir em repouso",
        "sleep_sub": "O companheiro dorme após sete segundos sem movimento.",
        "still_title": "Reduzir movimento",
        "still_sub": "Mantém o animal parado enquanto segue o ponteiro.",
        "toys_title": "Brincar em repouso",
        "toys_sub": "Um novelo de lã aparece após dez segundos sem mover o ponteiro.",
        "sounds_title": "Sons suaves",
        "sounds_sub": "Tons suaves ao clicar e quando o brinquedo aparece.",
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
    },
    "th": {
        "settings": "การตั้งค่า",
        "subtitle": "สัตว์จะติดตามตัวชี้บนเดสก์ท็อป Deepin",
        "preview_title": "ตัวอย่าง",
        "preview_hint": "เลื่อนตัวชี้ในตัวอย่างแล้วคลิกหรือลาก",
        "behaviour_title": "การทำงาน",
        "sleep_title": "นอนเมื่อไม่ได้ใช้งาน",
        "sleep_sub": "เพื่อนจะหลับหลังจากไม่มีการเคลื่อนไหวเจ็ดวินาที",
        "still_title": "ลดการเคลื่อนไหว",
        "still_sub": "ทำให้สัตว์อยู่นิ่งขณะติดตามตัวชี้",
        "toys_title": "เล่นเมื่ออยู่นิ่ง",
        "toys_sub": "ลูกไหมพรมจะปรากฏหลังตัวชี้ไม่ขยับสิบวินาที",
        "sounds_title": "เสียงเบา ๆ",
        "sounds_sub": "เสียงนุ่มเมื่อคลิกและเมื่อของเล่นปรากฏ",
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
    },
    "zh": {
        "settings": "设置",
        "subtitle": "动物会在 Deepin 桌面上跟随指针",
        "preview_title": "预览",
        "preview_hint": "在预览中移动指针并单击或拖动。",
        "behaviour_title": "行为",
        "sleep_title": "空闲时睡觉",
        "sleep_sub": "七秒没有移动后，伙伴会小睡。",
        "still_title": "减少动作",
        "still_sub": "跟随指针时让动物保持不动。",
        "toys_title": "静止时玩耍",
        "toys_sub": "指针十秒不动后会出现毛线球。",
        "sounds_title": "轻柔声音",
        "sounds_sub": "点击时和玩具出现时播放轻柔音调。",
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
        self._icon_buttons: list[QToolButton] = []
        self._seq = 0

        self._load()
        self._lang = effective_language(self.values["Language"])

        root = QVBoxLayout(self)
        root.setContentsMargins(20, 20, 20, 20)
        root.setSpacing(14)
        root.addWidget(self._build_header())

        content = QHBoxLayout()
        content.setSpacing(16)
        root.addLayout(content)

        left = QWidget()
        left.setFixedWidth(360)
        left_lay = QVBoxLayout(left)
        left_lay.setContentsMargins(0, 0, 0, 0)
        left_lay.setSpacing(12)
        left_lay.addWidget(self._build_preview_card(), 0)
        left_lay.addWidget(self._build_behaviour_card(), 0)
        left_lay.addStretch(1)
        content.addWidget(left, 0)

        right = QWidget()
        right_lay = QVBoxLayout(right)
        right_lay.setContentsMargins(0, 0, 0, 0)
        right_lay.setSpacing(12)
        right_lay.addWidget(self._build_animal_card(), 0)
        right_lay.addWidget(self._build_tracking_card(), 0)
        right_lay.addStretch(1)
        content.addWidget(right, 1)

        root.addWidget(self._build_footer())

        self.setFixedWidth(820)
        self.layout().activate()
        wanted = self.layout().sizeHint().height()
        self.setFixedHeight(max(wanted, self.minimumSizeHint().height()))

        self._retranslate()
        self._sync_controls()
        # Labels were empty when the first height was measured; measure again
        # with the real translated text and word-wrapped subtitles.
        self.layout().activate()
        self.setFixedHeight(max(self.layout().sizeHint().height(), self.minimumSizeHint().height()))
        self._poll_timer = QTimer(self)
        self._poll_timer.setInterval(300)
        self._poll_timer.timeout.connect(self._poll_file)
        self._poll_timer.start()

        self._preview_timer = QTimer(self)
        self._preview_timer.setInterval(33)
        self._preview_timer.timeout.connect(self._preview_tick)
        self._preview_timer.start()
        self._last_visible = True

    # --- Config ------------------------------------------------------------
    def _load(self) -> None:
        try:
            data = json.loads(self.path.read_text())
        except (OSError, ValueError):
            return
        if not isinstance(data, dict):
            return
        for key, default in DEFAULTS.items():
            value = data.get(key, default)
            if key in ("Coat", "Size", "Gap", "Speed"):
                if isinstance(value, int) and not isinstance(value, bool):
                    self.values[key] = value
            elif key == "Language":
                if isinstance(value, str) and (value == "" or value in TEXTS):
                    self.values[key] = value
            elif isinstance(value, bool):
                self.values[key] = value
        self._clamp()

    def _clamp(self) -> None:
        v = self.values
        v["Coat"] = max(0, min(len(NAMES) - 1, int(v["Coat"])))
        v["Size"] = max(32, min(116, int(v["Size"])))
        v["Gap"] = max(0, min(32, int(v["Gap"])))
        v["Speed"] = max(0, min(100, int(v["Speed"])))
        if not isinstance(v.get("Language"), str) or (v["Language"] != "" and v["Language"] not in TEXTS):
            v["Language"] = ""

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
            print(f"{APP_NAME} settings: cannot save {self.path}: {err}", file=sys.stderr)

    def _flush_save(self) -> None:
        self._save()

    def _changed(self) -> None:
        if self._loading:
            return
        self._save_timer.start()

    def _poll_file(self) -> None:
        # Never read the old file while our own click is waiting to be saved.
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
        other = dict(self.values)
        for key, default in DEFAULTS.items():
            if key in data:
                other[key] = data[key]
        if other == self.values:
            return
        self.values = other
        self._clamp()
        self._lang = effective_language(self.values["Language"])
        self._retranslate()
        self._sync_controls()

    # --- UI builders -------------------------------------------------------
    def _build_header(self) -> QWidget:
        header = QWidget()
        lay = QHBoxLayout(header)
        lay.setContentsMargins(0, 0, 0, 4)
        lay.setSpacing(16)
        icon = QLabel()
        icon.setAlignment(Qt.AlignmentFlag.AlignCenter)
        path = app_icon_path()
        if path:
            pm = QPixmap(path).scaled(56, 56, Qt.AspectRatioMode.KeepAspectRatio,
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
        self.lang_combo.setFixedWidth(140)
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

    def _build_behaviour_card(self) -> QWidget:
        self.behaviour_card, lay = _card("")
        self.sleep_title, self.sleep_sub, self.sleep_switch = self._switch_row(
            lay, "", "", "NoSleep", checked=not self.values["NoSleep"], invert=True)
        self.still_title, self.still_sub, self.still_switch = self._switch_row(
            lay, "", "", "Still")
        self.toys_title, self.toys_sub, self.toys_switch = self._switch_row(
            lay, "", "", "Toys")
        self.sounds_title, self.sounds_sub, self.sounds_switch = self._switch_row(
            lay, "", "", "Sounds")
        self.hide_pointer_title, self.hide_pointer_sub, self.hide_pointer_switch = self._switch_row(
            lay, "", "", "HidePointer")
        return self.behaviour_card

    def _switch_row(self, lay, title: str, subtitle: str, key: str,
                    checked: bool = False, invert: bool = False):
        row = QHBoxLayout()
        row.setContentsMargins(0, 0, 0, 0)
        row.setSpacing(12)
        text_lay = QVBoxLayout()
        text_lay.setContentsMargins(0, 0, 0, 0)
        text_lay.setSpacing(2)
        title_lbl = _label(title, "sc-card-title")
        sub_lbl = _label(subtitle, "sc-card-subtitle", wrap=True)
        # Word-wrapped labels report a one-line height before the real width is
        # known; reserve two lines so the rows never overlap after translation.
        sub_lbl.setMinimumHeight(sub_lbl.fontMetrics().lineSpacing() * 2)
        text_lay.addWidget(title_lbl)
        text_lay.addWidget(sub_lbl)
        row.addLayout(text_lay, 1)
        switch = Switch(checked)
        switch.toggled.connect(lambda on, k=key, inv=invert: self._set_bool(k, on, inv))
        row.addWidget(switch, 0, Qt.AlignmentFlag.AlignVCenter)
        lay.addLayout(row)
        return title_lbl, sub_lbl, switch

    def _set_bool(self, key: str, on: bool, invert: bool) -> None:
        if self._loading:
            return
        self.values[key] = (not on) if invert else on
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

    def _set_int(self, key: str, value: int) -> None:
        if self._loading:
            return
        self.values[key] = int(value)
        self._changed()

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
        self._lang = code
        self._changed()
        self._retranslate()
        self._sync_controls()

    def _retranslate(self) -> None:
        if not hasattr(self, "lang_combo"):
            return
        lang = self._lang
        self.setWindowTitle(APP_NAME + " — " + tr(lang, "settings"))
        self.header_sub.setText(tr(lang, "subtitle"))
        self.language_caption.setText(tr(lang, "language"))
        self.lang_combo.setToolTip(tr(lang, "language_tip"))
        self.preview_card.setTitle(tr(lang, "preview_title"))
        self.preview_hint.setText(tr(lang, "preview_hint"))
        self.behaviour_card.setTitle(tr(lang, "behaviour_title"))
        self.sleep_title.setText(tr(lang, "sleep_title"))
        self.sleep_sub.setText(tr(lang, "sleep_sub"))
        self.still_title.setText(tr(lang, "still_title"))
        self.still_sub.setText(tr(lang, "still_sub"))
        self.toys_title.setText(tr(lang, "toys_title"))
        self.toys_sub.setText(tr(lang, "toys_sub"))
        self.sounds_title.setText(tr(lang, "sounds_title"))
        self.sounds_sub.setText(tr(lang, "sounds_sub"))
        self.hide_pointer_title.setText(tr(lang, "hide_pointer_title"))
        self.hide_pointer_sub.setText(tr(lang, "hide_pointer_sub"))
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
        self._loading = True
        try:
            code = effective_language(self.values["Language"])
            idx = LANG_CODES.index(code)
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
            self.gap_slider.setValue(self.values["Gap"])
            self.speed_slider.setValue(self.values["Speed"])
            self.sleep_switch.setChecked(not self.values["NoSleep"])
            self.still_switch.setChecked(self.values["Still"])
            self.toys_switch.setChecked(self.values["Toys"])
            self.sounds_switch.setChecked(self.values["Sounds"])
            self.hide_pointer_switch.setChecked(self.values["HidePointer"])
            self.preview.set_portrait(icon_path(coat), animal_name(self._lang, coat))
        finally:
            self._loading = False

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
        # Read the newest frame from the companion, if it is running.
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


class AppController:
    def __init__(self, app: QApplication) -> None:
        self.app = app
        self.dark = get_dark()
        self.accent = get_accent()
        self._apply()
        self.window = SettingsWindow(ARGS.config)
        self.timer = QTimer(app)
        self.timer.setInterval(2000)
        self.timer.timeout.connect(self._poll_theme)
        self.timer.start()

    def _apply(self) -> None:
        apply_palette(self.app, self.dark, self.accent)
        base_px = font_px(self.app)
        self.app.setStyleSheet(get_css(self.accent, self.dark, base_px))

    def _poll_theme(self) -> None:
        dark, accent = get_dark(), get_accent()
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
    qt_app.setApplicationDisplayName(APP_NAME)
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
