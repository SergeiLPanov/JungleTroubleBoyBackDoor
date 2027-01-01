// Package assets загружает и рисует картинки, проигрывает звуки.
package assets

import (
	"bytes"
	"embed"
	"image/png"
	"io"
	"io/fs" // обход встроенных папок
	"log"
	"math"
	"path"    // разбор путей
	"strconv" // число в строку

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

//go:embed files
var files embed.FS

const sampleRate = 44100

var (
	images   = map[string]*ebiten.Image{}
	sounds   = map[string][]byte{}
	audioCtx = audio.NewContext(sampleRate)
	loop     *audio.Player
	loopName string
)

// Настройки звука.
var MusicOn, SoundOn = true, true

// ToggleMusic включает и выключает музыку и фоновые звуки.
func ToggleMusic() {
	MusicOn = !MusicOn
	if loop != nil {
		loop.SetVolume(musicVolume())
	}
}

func musicVolume() float64 {
	if MusicOn {
		return 0.5
	}
	return 0
}

// paths хранит, в какой папке лежит каждый файл: "h3.png" → "files/hero/h3.png".
var paths = index() // строится один раз при запуске

// index обходит все папки внутри files.
func index() map[string]string { // ключ: имя файла, значение: полный путь
	found := map[string]string{}                                                       // пустой список
	err := fs.WalkDir(files, "files", func(p string, d fs.DirEntry, err error) error { // всё дерево
		if err != nil || d.IsDir() { // ошибка или папка
			return err // папки пропускаем
		} // конец проверки
		name := path.Base(p)            // имя без папок
		if old, ok := found[name]; ok { // такое имя уже было
			log.Fatalf("два файла с одним именем: %s и %s", old, p) // непонятно, какой брать
		} // конец проверки
		found[name] = p // запоминаем путь
		return nil      // дальше
	}) // конец обхода
	if err != nil { // обход не удался
		log.Fatal(err) // завершаем программу
	} // конец проверки
	return found // готовый список
} // конец index

// read возвращает файл по имени, в какой бы папке он ни лежал.
func read(name string) []byte { // name вместе с расширением
	p, ok := paths[name] // ищем путь
	if !ok {             // файла нет
		log.Fatalf("нет файла ассета: %s", name) // сообщаем, какого
	} // конец проверки
	return must(files.ReadFile(p)) // читаем
} // конец read

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func Image(name string) *ebiten.Image {
	if images[name] == nil {
		data := read(name + ".png")
		images[name] = ebiten.NewImageFromImage(must(png.Decode(bytes.NewReader(data))))
	}
	return images[name]
}

// Draw рисует картинку так, что точка (ax, ay) попадает в (x, y).
func Draw(dst *ebiten.Image, name string, x, y, ax, ay, deg, sx, sy float64) {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-ax, -ay)
	op.GeoM.Scale(sx, sy)
	op.GeoM.Rotate(deg * math.Pi / 180)
	op.GeoM.Translate(x, y)
	dst.DrawImage(Image(name), op)
}

func pcm(name string) []byte {
	if sounds[name] == nil {
		data := read(name + ".wav")
		s := must(wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(data)))
		sounds[name] = must(io.ReadAll(s))
	}
	return sounds[name]
}

func Play(name string) {
	if SoundOn {
		audioCtx.NewPlayerFromBytes(pcm(name)).Play()
	}
}

// Loop включает фоновый звук по кругу, заменяя предыдущий.
func Loop(name string) {
	if name == loopName {
		return
	}
	if loop != nil {
		loop.Close()
	}
	b := pcm(name)
	loop = must(audioCtx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(b), int64(len(b)))))
	loop.SetVolume(musicVolume())
	loop.Play()
	loopName = name
}

// exists сообщает, есть ли картинка с таким именем.
func exists(name string) bool { // name без расширения
	_, ok := paths[name+".png"]
	return ok // есть ли такая картинка
} // конец exists

// Count считает кадры, пронумерованные подряд: prefix1, prefix2 и так далее.
func Count(prefix string) int { // возвращает число кадров
	n := 0                                   // пока ни одного
	for exists(prefix + strconv.Itoa(n+1)) { // есть следующий кадр
		n++ // считаем его
	} // конец цикла
	return n // сколько нашли
} // конец Count
