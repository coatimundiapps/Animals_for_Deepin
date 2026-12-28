// Command assets produces the optional Linux Xcursor theme and the settings
// portraits. Run it from the module root before packaging the Deepin package.
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"

	"catcursor/internal/cat"
	"catcursor/internal/cursor"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func save(name string, b []byte) {
	must(os.MkdirAll(filepath.Dir(name), 0755))
	must(os.WriteFile(name, b, 0644))
}
func main() {
	// Native app icon comes from the artwork in assets/.
	source, err := os.ReadFile("assets/animals-cursor.png")
	must(err)
	_, err = png.Decode(bytes.NewReader(source))
	must(err)
	save("out/icon.png", source)
	save("out/Settings/app.png", source)
	proof := image.NewRGBA(image.Rect(0, 0, 680, 292))
	draw.Draw(proof, proof.Rect, &image.Uniform{color.RGBA{241, 239, 232, 255}}, image.Point{}, draw.Src)
	draw.Draw(proof, image.Rect(0, 146, 680, 292), &image.Uniform{color.RGBA{42, 49, 55, 255}}, image.Point{}, draw.Src)
	var r cat.Renderer
	for i, name := range []string{"Black", "Orange"} {
		coat := cat.Coat(i)
		dir := "out/Linux/CatCursor-" + name
		save(dir+"/index.theme", []byte("[Icon Theme]\nName=Cat Cursor "+name+"\nComment=Animated cat with a precision arrow\nInherits=Adwaita,breeze_cursors,hicolor\n"))
		save(dir+"/cursors/left_ptr", cursor.Xcursor(coat))
		for j, n := range []int{32, 48, 64, 96, 128} {
			img := cursor.Render(&r, coat, n, 0)
			draw.Draw(proof, img.Bounds().Add(image.Pt(68+j*136-n/2, i*146+73-n/2)), img, image.Point{}, draw.Over)
		}
	}
	save("out/native-preview.png", cat.PNG(proof))
	// Portraits for the Qt 6 settings window.
	for i := 0; i < cat.Coats; i++ {
		save(fmt.Sprintf("out/Settings/%d.png", i), cat.PNG(cat.Icon(cat.Coat(i), 96)))
	}
}
