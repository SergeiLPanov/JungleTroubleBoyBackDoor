# Hunter (Go + Ebitengine)

Ремейк старой flash-игры начала 2000-х годов.

> **Внимание!** Эта игра может принести играющему нравственные страдания. Запускайте её на свой страх и риск.

Нужен Go 1.22+ (на Linux ещё пакеты для X11/OpenGL/ALSA из документации Ebitengine).

    go mod tidy
    go run .

Стрелки: движение, пробел: выстрел, Ctrl/Enter: перезарядка, Esc: пауза.

В меню: Enter: начать, H: управление, S: настройки.

## Структура

    internal/assets   картинки и звуки (файлы в files/)
    internal/entity   охотник, враги, анимации
    internal/weapon   оружие
    internal/world    карта
    internal/game     правила, состояния, состав уровней

## Как расширять

- Враг: новая переменная Kind в entity/enemy.go, спрайты в assets/files, затем добавить его в planFor (game/levels.go).
- Оружие: новая переменная Weapon в weapon/weapon.go и присвоить её g.weapon. Смены оружия в игре пока нет.
- Уровни: planFor в game/levels.go.
