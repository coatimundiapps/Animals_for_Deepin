package main

import (
	"os"
	"strings"

	"catcursor/internal/cat"
)

// DetectLanguage reads the desktop locale. Every unsupported locale falls
// back to English.
func DetectLanguage() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		value := os.Getenv(name)
		if value == "" {
			continue
		}
		code := value
		if i := strings.IndexAny(code, "._-@"); i >= 0 {
			code = code[:i]
		}
		code = strings.ToLower(code)
		if cat.ValidLanguage(code) && code != "" {
			return code
		}
		return "en"
	}
	return "en"
}

// EffectiveLanguage is the explicit language, or the detected one when the
// preference is empty.
func EffectiveLanguage(lang string) string {
	if lang == "" {
		return DetectLanguage()
	}
	if !cat.ValidLanguage(lang) {
		return "en"
	}
	return lang
}

// T returns the translation of a menu text. A missing translation shows the
// English text.
func T(lang, key string) string {
	if table, ok := stringsByLanguage[lang]; ok {
		if text, ok := table[key]; ok {
			return text
		}
	}
	if text, ok := stringsByLanguage["en"][key]; ok {
		return text
	}
	return key
}

// AnimalName returns the translated animal name for a coat.
func AnimalName(lang string, c cat.Coat) string {
	english := c.Name()
	if table, ok := animalNamesByLanguage[lang]; ok {
		if name, ok := table[english]; ok {
			return name
		}
	}
	return english
}

// stringsByLanguage holds the tray menu texts. Animal names are in
// animalNamesByLanguage because they are keyed by the English name.
var stringsByLanguage = map[string]map[string]string{
	"en": {
		"settings":      "Settings…",
		"settings_tip":  "Choose an animal and adjust tracking",
		"showhide_tip":  "Show or hide your companion",
		"pause":         "Pause %s",
		"resume":        "Resume %s",
		"cat":           "cat",
		"animal":        "Animal",
		"size":          "Size",
		"gap":           "Pointer gap",
		"speed":         "Max follow speed",
		"size_small":    "Small",
		"size_medium":   "Medium",
		"size_large":    "Large",
		"size_xl":       "Extra large",
		"gap_close":     "Close",
		"gap_normal":    "Normal",
		"gap_wide":      "Wide",
		"speed_slow":    "Slow chase",
		"speed_quick":   "Quick chase",
		"speed_instant": "Instant",
		"opt_sleep":     "Sleep when idle",
		"opt_still":     "Reduce motion",
		"reset":         "Reset preferences",
		"quit":          "Quit %s",
	},
	"de": {
		"settings":      "Einstellungen…",
		"settings_tip":  "Tier wählen und Verfolgung einstellen",
		"showhide_tip":  "Begleiter anzeigen oder ausblenden",
		"pause":         "%s pausieren",
		"resume":        "%s fortsetzen",
		"cat":           "Katze",
		"animal":        "Tier",
		"size":          "Größe",
		"gap":           "Zeigerabstand",
		"speed":         "Max. Folgetempo",
		"size_small":    "Klein",
		"size_medium":   "Mittel",
		"size_large":    "Groß",
		"size_xl":       "Sehr groß",
		"gap_close":     "Nah",
		"gap_normal":    "Normal",
		"gap_wide":      "Weit",
		"speed_slow":    "Langsame Verfolgung",
		"speed_quick":   "Schnelle Verfolgung",
		"speed_instant": "Sofort",
		"opt_sleep":     "Bei Inaktivität schlafen",
		"opt_still":     "Bewegung reduzieren",
		"reset":         "Einstellungen zurücksetzen",
		"quit":          "%s beenden",
	},
	"es": {
		"settings":      "Configuración…",
		"settings_tip":  "Elige un animal y ajusta el seguimiento",
		"showhide_tip":  "Mostrar u ocultar tu compañero",
		"pause":         "Pausar %s",
		"resume":        "Reanudar %s",
		"cat":           "gato",
		"animal":        "Animal",
		"size":          "Tamaño",
		"gap":           "Distancia del puntero",
		"speed":         "Velocidad máxima",
		"size_small":    "Pequeño",
		"size_medium":   "Mediano",
		"size_large":    "Grande",
		"size_xl":       "Muy grande",
		"gap_close":     "Cerca",
		"gap_normal":    "Normal",
		"gap_wide":      "Amplio",
		"speed_slow":    "Persecución lenta",
		"speed_quick":   "Persecución rápida",
		"speed_instant": "Instantáneo",
		"opt_sleep":     "Dormir en reposo",
		"opt_still":     "Reducir movimiento",
		"reset":         "Restablecer preferencias",
		"quit":          "Salir de %s",
	},
	"fr": {
		"settings":      "Réglages…",
		"settings_tip":  "Choisir un animal et régler le suivi",
		"showhide_tip":  "Afficher ou masquer votre compagnon",
		"pause":         "Mettre %s en pause",
		"resume":        "Reprendre %s",
		"cat":           "chat",
		"animal":        "Animal",
		"size":          "Taille",
		"gap":           "Écart du pointeur",
		"speed":         "Vitesse max",
		"size_small":    "Petit",
		"size_medium":   "Moyen",
		"size_large":    "Grand",
		"size_xl":       "Très grand",
		"gap_close":     "Proche",
		"gap_normal":    "Normal",
		"gap_wide":      "Large",
		"speed_slow":    "Poursuite lente",
		"speed_quick":   "Poursuite rapide",
		"speed_instant": "Instantané",
		"opt_sleep":     "Dormir au repos",
		"opt_still":     "Réduire les mouvements",
		"reset":         "Réinitialiser les préférences",
		"quit":          "Quitter %s",
	},
	"ja": {
		"settings":      "設定…",
		"settings_tip":  "動物を選び、追跡を調整",
		"showhide_tip":  "仲間を表示または非表示",
		"pause":         "%s を一時停止",
		"resume":        "%s を再開",
		"cat":           "猫",
		"animal":        "動物",
		"size":          "サイズ",
		"gap":           "ポインターとの間隔",
		"speed":         "最大追跡速度",
		"size_small":    "小",
		"size_medium":   "中",
		"size_large":    "大",
		"size_xl":       "特大",
		"gap_close":     "近い",
		"gap_normal":    "標準",
		"gap_wide":      "広い",
		"speed_slow":    "ゆっくり追う",
		"speed_quick":   "すばやく追う",
		"speed_instant": "即時",
		"opt_sleep":     "アイドル時に眠る",
		"opt_still":     "動きを減らす",
		"reset":         "設定をリセット",
		"quit":          "%s を終了",
	},
	"pt": {
		"settings":      "Configurações…",
		"settings_tip":  "Escolha um animal e ajuste o rastreamento",
		"showhide_tip":  "Mostrar ou ocultar seu companheiro",
		"pause":         "Pausar %s",
		"resume":        "Retomar %s",
		"cat":           "gato",
		"animal":        "Animal",
		"size":          "Tamanho",
		"gap":           "Distância do ponteiro",
		"speed":         "Velocidade máxima",
		"size_small":    "Pequeno",
		"size_medium":   "Médio",
		"size_large":    "Grande",
		"size_xl":       "Muito grande",
		"gap_close":     "Perto",
		"gap_normal":    "Normal",
		"gap_wide":      "Largo",
		"speed_slow":    "Perseguição lenta",
		"speed_quick":   "Perseguição rápida",
		"speed_instant": "Instantâneo",
		"opt_sleep":     "Dormir em repouso",
		"opt_still":     "Reduzir movimento",
		"reset":         "Redefinir preferências",
		"quit":          "Sair de %s",
	},
	"th": {
		"settings":      "การตั้งค่า…",
		"settings_tip":  "เลือกสัตว์และปรับการติดตาม",
		"showhide_tip":  "แสดงหรือซ่อนเพื่อน",
		"pause":         "หยุด %s",
		"resume":        "เล่น %s ต่อ",
		"cat":           "แมว",
		"animal":        "สัตว์",
		"size":          "ขนาด",
		"gap":           "ระยะห่างจากตัวชี้",
		"speed":         "ความเร็วสูงสุด",
		"size_small":    "เล็ก",
		"size_medium":   "กลาง",
		"size_large":    "ใหญ่",
		"size_xl":       "ใหญ่มาก",
		"gap_close":     "ใกล้",
		"gap_normal":    "ปกติ",
		"gap_wide":      "กว้าง",
		"speed_slow":    "ตามช้า",
		"speed_quick":   "ตามเร็ว",
		"speed_instant": "ทันที",
		"opt_sleep":     "นอนเมื่อไม่ได้ใช้งาน",
		"opt_still":     "ลดการเคลื่อนไหว",
		"reset":         "รีเซ็ตการตั้งค่า",
		"quit":          "ออกจาก %s",
	},
	"zh": {
		"settings":      "设置…",
		"settings_tip":  "选择动物并调整跟踪",
		"showhide_tip":  "显示或隐藏你的伙伴",
		"pause":         "暂停 %s",
		"resume":        "恢复 %s",
		"cat":           "猫",
		"animal":        "动物",
		"size":          "大小",
		"gap":           "指针间距",
		"speed":         "最大跟随速度",
		"size_small":    "小",
		"size_medium":   "中",
		"size_large":    "大",
		"size_xl":       "特大",
		"gap_close":     "近",
		"gap_normal":    "正常",
		"gap_wide":      "宽",
		"speed_slow":    "慢速追赶",
		"speed_quick":   "快速追赶",
		"speed_instant": "立即",
		"opt_sleep":     "空闲时睡觉",
		"opt_still":     "减少动作",
		"reset":         "重置首选项",
		"quit":          "退出 %s",
	},
}

// animalNamesByLanguage maps the English animal name to its translation.
var animalNamesByLanguage = map[string]map[string]string{
	"en": {},
	"de": {
		"Coati": "Coati", "Deepin": "Deepin", "Black cat": "Schwarze Katze",
		"Orange tabby": "Orangefarbene Katze", "Dog": "Hund", "Fox": "Fuchs",
		"Rabbit": "Hase", "Bear": "Bär", "Panda": "Panda", "Koala": "Koala",
		"Tiger": "Tiger", "Lion": "Löwe", "Monkey": "Affe", "Raccoon": "Waschbär",
		"Red panda": "Roter Panda", "Squirrel": "Eichhörnchen", "Mouse": "Maus",
		"Hamster": "Hamster", "Hedgehog": "Igel", "Pig": "Schwein", "Cow": "Kuh",
		"Sheep": "Schaf", "Deer": "Reh", "Giraffe": "Giraffe", "Zebra": "Zebra",
		"Elephant": "Elefant", "Capybara": "Capybara", "Axolotl": "Axolotl",
		"Penguin": "Pinguin", "Duck": "Ente", "Chicken": "Huhn", "Owl": "Eule",
		"Frog": "Frosch", "Turtle": "Schildkröte",
	},
	"es": {
		"Coati": "Coati", "Deepin": "Deepin", "Black cat": "Gato negro",
		"Orange tabby": "Gato naranja", "Dog": "Perro", "Fox": "Zorro",
		"Rabbit": "Conejo", "Bear": "Oso", "Panda": "Panda", "Koala": "Koala",
		"Tiger": "Tigre", "Lion": "León", "Monkey": "Mono", "Raccoon": "Mapache",
		"Red panda": "Panda rojo", "Squirrel": "Ardilla", "Mouse": "Ratón",
		"Hamster": "Hámster", "Hedgehog": "Erizo", "Pig": "Cerdo", "Cow": "Vaca",
		"Sheep": "Oveja", "Deer": "Ciervo", "Giraffe": "Jirafa", "Zebra": "Cebra",
		"Elephant": "Elefante", "Capybara": "Capibara", "Axolotl": "Ajolote",
		"Penguin": "Pingüino", "Duck": "Pato", "Chicken": "Gallina", "Owl": "Búho",
		"Frog": "Rana", "Turtle": "Tortuga",
	},
	"fr": {
		"Coati": "Coati", "Deepin": "Deepin", "Black cat": "Chat noir",
		"Orange tabby": "Chat roux", "Dog": "Chien", "Fox": "Renard",
		"Rabbit": "Lapin", "Bear": "Ours", "Panda": "Panda", "Koala": "Koala",
		"Tiger": "Tigre", "Lion": "Lion", "Monkey": "Singe", "Raccoon": "Raton laveur",
		"Red panda": "Panda roux", "Squirrel": "Écureuil", "Mouse": "Souris",
		"Hamster": "Hamster", "Hedgehog": "Hérisson", "Pig": "Cochon", "Cow": "Vache",
		"Sheep": "Mouton", "Deer": "Cerf", "Giraffe": "Girafe", "Zebra": "Zèbre",
		"Elephant": "Éléphant", "Capybara": "Capybara", "Axolotl": "Axolotl",
		"Penguin": "Pingouin", "Duck": "Canard", "Chicken": "Poule", "Owl": "Chouette",
		"Frog": "Grenouille", "Turtle": "Tortue",
	},
	"ja": {
		"Coati": "コアティ", "Deepin": "ディーピン", "Black cat": "黒猫",
		"Orange tabby": "茶トラ", "Dog": "犬", "Fox": "キツネ", "Rabbit": "ウサギ",
		"Bear": "クマ", "Panda": "パンダ", "Koala": "コアラ", "Tiger": "トラ",
		"Lion": "ライオン", "Monkey": "サル", "Raccoon": "アライグマ",
		"Red panda": "レッサーパンダ", "Squirrel": "リス", "Mouse": "ネズミ",
		"Hamster": "ハムスター", "Hedgehog": "ハリネズミ", "Pig": "ブタ",
		"Cow": "ウシ", "Sheep": "ヒツジ", "Deer": "シカ", "Giraffe": "キリン",
		"Zebra": "シマウマ", "Elephant": "ゾウ", "Capybara": "カピバラ",
		"Axolotl": "ウーパールーパー", "Penguin": "ペンギン", "Duck": "アヒル",
		"Chicken": "ニワトリ", "Owl": "フクロウ", "Frog": "カエル", "Turtle": "カメ",
	},
	"pt": {
		"Coati": "Coati", "Deepin": "Deepin", "Black cat": "Gato preto",
		"Orange tabby": "Gato laranja", "Dog": "Cão", "Fox": "Raposa",
		"Rabbit": "Coelho", "Bear": "Urso", "Panda": "Panda", "Koala": "Coala",
		"Tiger": "Tigre", "Lion": "Leão", "Monkey": "Macaco", "Raccoon": "Guaxinim",
		"Red panda": "Panda-vermelho", "Squirrel": "Esquilo", "Mouse": "Rato",
		"Hamster": "Hamster", "Hedgehog": "Ouriço", "Pig": "Porco", "Cow": "Vaca",
		"Sheep": "Ovelha", "Deer": "Veado", "Giraffe": "Girafa", "Zebra": "Zebra",
		"Elephant": "Elefante", "Capybara": "Capivara", "Axolotl": "Axolote",
		"Penguin": "Pinguim", "Duck": "Pato", "Chicken": "Galinha", "Owl": "Coruja",
		"Frog": "Rã", "Turtle": "Tartaruga",
	},
	"th": {
		"Coati": "โคอาติ", "Deepin": "ดีพิน", "Black cat": "แมวดำ",
		"Orange tabby": "แมวส้ม", "Dog": "หมา", "Fox": "จิ้งจอก", "Rabbit": "กระต่าย",
		"Bear": "หมี", "Panda": "แพนด้า", "Koala": "หมีโคอาลา", "Tiger": "เสือ",
		"Lion": "สิงโต", "Monkey": "ลิง", "Raccoon": "แรคคูน", "Red panda": "แพนด้าแดง",
		"Squirrel": "กระรอก", "Mouse": "หนู", "Hamster": "แฮมสเตอร์",
		"Hedgehog": "เม่น", "Pig": "หมู", "Cow": "วัว", "Sheep": "แกะ", "Deer": "กวาง",
		"Giraffe": "ยีราฟ", "Zebra": "ม้าลาย", "Elephant": "ช้าง",
		"Capybara": "คาปิบารา", "Axolotl": "แอกโซลอเติล", "Penguin": "เพนกวิน",
		"Duck": "เป็ด", "Chicken": "ไก่", "Owl": "นกฮูก", "Frog": "กบ", "Turtle": "เต่า",
	},
	"zh": {
		"Coati": "长鼻浣熊", "Deepin": "Deepin 浣熊", "Black cat": "黑猫",
		"Orange tabby": "橘猫", "Dog": "狗", "Fox": "狐狸", "Rabbit": "兔子",
		"Bear": "熊", "Panda": "熊猫", "Koala": "考拉", "Tiger": "老虎",
		"Lion": "狮子", "Monkey": "猴子", "Raccoon": "浣熊", "Red panda": "小熊猫",
		"Squirrel": "松鼠", "Mouse": "老鼠", "Hamster": "仓鼠", "Hedgehog": "刺猬",
		"Pig": "猪", "Cow": "奶牛", "Sheep": "绵羊", "Deer": "鹿", "Giraffe": "长颈鹿",
		"Zebra": "斑马", "Elephant": "大象", "Capybara": "水豚", "Axolotl": "美西螈",
		"Penguin": "企鹅", "Duck": "鸭子", "Chicken": "鸡", "Owl": "猫头鹰",
		"Frog": "青蛙", "Turtle": "乌龟",
	},
}
