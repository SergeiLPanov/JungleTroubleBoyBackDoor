package game // пакет игровой логики

import ( // начало импортов
	"strconv" // число в строку

	"github.com/hajimehoshi/ebiten/v2" // движок Ebitengine

	"hunter/internal/assets" // картинки и звуки
) // конец импортов

const (
	caughtTicks = 105 // вся сцена поимки: 105 тиков = 3,5 секунды
	cloudTicks  = 30  // из них первую секунду идёт облако пыли
)

// caughtFrames — сколько своих кадров c1.png, c2.png… лежит в папке caught.
var caughtFrames = assets.Count("c") // считается один раз при запуске

// drawHunter рисует охотника, а во время поимки — ваши кадры вместо него.
func (g *Game) drawHunter(s *ebiten.Image) { // s — холст уровня
	elapsed := caughtTicks - g.caught                               // сколько тиков прошло с поимки
	if g.caught == 0 || caughtFrames == 0 || elapsed < cloudTicks { // обычная игра, облако или своих кадров нет
		g.hunter.Draw(s) // рисуем охотника как обычно
		return           // готово
	} // конец проверки
	// После облака кадры идут по кругу, по 4 тика на кадр.
	i := (elapsed - cloudTicks) / 1 % caughtFrames // номер кадра с нуля
	img := "c" + strconv.Itoa(i+1)                 // имя картинки
	b := assets.Image(img).Bounds()                // её размеры
	// Центр картинки ставится в точку охотника, поэтому размер может быть любым.
	assets.Draw(s, img, g.hunter.X, g.hunter.Y, float64(b.Dx())/2, float64(b.Dy())/2, 0, 1, 1) // рисуем кадр
} // конец drawHunter
