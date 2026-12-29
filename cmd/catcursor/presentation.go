package main

import "strings"

// Dedicated meeting, screen-sharing and recording applications pause the
// companion when the presentation mode is on. Class names come from WM_CLASS.
var presentationTokens = map[string]bool{
	"zoom": true, "zoomwebinar": true,
	"teams": true, "webex": true, "webexstart": true,
	"wemeet": true, "wemeetapp": true, "dingtalk": true,
	"skype": true, "skypeforlinux": true,
	"obs": true, "obs64": true,
	"simplescreenrecorder": true, "kazam": true, "vokoscreen": true,
	"kooha": true, "recordmydesktop": true,
	"xdg": true, // combined with desktop-portal below
}

var presentationPhrases = []string{
	"ms-teams", "microsoft teams", "tencent-meeting", "deepin-meeting",
	"xdg-desktop-portal", "obs-studio", "vokoscreen-ng", "gpu-screen-recorder",
}

// Window title phrases for meetings and active screen sharing in browsers and
// other shared windows.
var presentationTitles = []string{
	"google meet", "meet - ", "meet.google",
	"zoom meeting", "zoom webinar", "microsoft teams", "teams meeting", "webex meeting",
	"jitsi meet", "appear.in", "whereby", "huddle",
	"screen sharing", "screen share", "sharing your screen", "is sharing",
	"share screen", "started sharing", "presentation mode",
	"partage d'écran", "partage d’écran", "partage de l'écran", "partage de l’écran",
	"partage d ecran", "partage de l ecran", "visioconférence", "visioconference",
	"bildschirmfreigabe", "bildschirm teilen",
	"compartir pantalla", "compartilhamento de tela", "compartilhando a tela",
	"画面共有", "屏幕共享", "正在共享", "การแชร์หน้าจอ", "แชร์หน้าจอ",
}

func presentationMatch(class, title string) bool {
	cls := strings.ToLower(class)
	if cls == "" && title == "" {
		return false
	}
	for _, p := range presentationPhrases {
		if strings.Contains(cls, p) {
			return true
		}
	}
	tokens := strings.FieldsFunc(cls, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
	for _, token := range tokens {
		if token == "xdg" {
			continue
		}
		if presentationTokens[token] {
			return true
		}
	}
	t := strings.ToLower(title)
	for _, p := range presentationTitles {
		if strings.Contains(t, p) {
			return true
		}
	}
	return false
}
