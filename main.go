package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 1000
	screenHeight = 600
)

// Структуры игры
type Vector2 struct {
	X, Y float64
}

func (v Vector2) Add(other Vector2) Vector2 {
	return Vector2{v.X + other.X, v.Y + other.Y}
}

func (v Vector2) Sub(other Vector2) Vector2 {
	return Vector2{v.X - other.X, v.Y - other.Y}
}

func (v Vector2) Mul(scalar float64) Vector2 {
	return Vector2{v.X * scalar, v.Y * scalar}
}

func (v Vector2) Length() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func (v Vector2) Normalize() Vector2 {
	length := v.Length()
	if length == 0 {
		return Vector2{0, 0}
	}
	return Vector2{v.X / length, v.Y / length}
}

// Игрок
type Player struct {
	Position  Vector2
	Target    Vector2
	HP        int
	MaxHP     int
	Size      float32
	Speed     float64
	Level     int
	Exp       int
	Shield    int
	Abilities map[string]*Ability
}

// Способность
type Ability struct {
	Name        string
	Cooldown    time.Duration
	MaxCooldown time.Duration
	LastUsed    time.Time
}

func (a *Ability) IsReady() bool {
	return time.Since(a.LastUsed) >= a.MaxCooldown
}

func (a *Ability) Use() {
	if a.IsReady() {
		a.LastUsed = time.Now()
	}
}

// Враг
type Enemy struct {
	Position Vector2
	HP       int
	MaxHP    int
	Size     float32
	Speed    float64
	Type     string
	Color    color.RGBA
}

// Частица
type Particle struct {
	Position Vector2
	Velocity Vector2
	Life     int
	MaxLife  int
	Color    color.RGBA
	Size     float32
}

// Снаряд
type Projectile struct {
	Position Vector2
	Velocity Vector2
	Damage   int
	Size     float32
	Life     int
	Color    color.RGBA
}

// Башня
type Tower struct {
	Position      Vector2
	HP            int
	MaxHP         int
	Team          string
	Range         float64
	Damage        int
	ShootCooldown time.Duration
	LastShot      time.Time
	Color         color.RGBA
}

// Основная игровая структура
type Game struct {
	Player      *Player
	Enemies     []*Enemy
	Towers      []*Tower
	Particles   []*Particle
	Projectiles []*Projectile
	Score       int
	GameOver    bool
	LastSpawn   time.Time
}

// Инициализация игры
func NewGame() *Game {
	game := &Game{
		Player: &Player{
			Position: Vector2{100, 300},
			Target:   Vector2{100, 300},
			HP:       100,
			MaxHP:    100,
			Size:     15,
			Speed:    3,
			Level:    1,
			Exp:      0,
			Shield:   0,
			Abilities: map[string]*Ability{
				"Q": {Name: "Киберудар", MaxCooldown: 3 * time.Second},
				"W": {Name: "Щит", MaxCooldown: 5 * time.Second},
				"E": {Name: "Телепорт", MaxCooldown: 8 * time.Second},
			},
		},
		Enemies:     make([]*Enemy, 0),
		Towers:      make([]*Tower, 0),
		Particles:   make([]*Particle, 0),
		Projectiles: make([]*Projectile, 0),
		Score:       0,
		GameOver:    false,
		LastSpawn:   time.Now(),
	}

	// Инициализация башен
	game.initTowers()

	return game
}

func (g *Game) initTowers() {
	// Башня игрока
	g.Towers = append(g.Towers, &Tower{
		Position:      Vector2{50, screenHeight / 2},
		HP:            200,
		MaxHP:         200,
		Team:          "player",
		Range:         150,
		Damage:        25,
		ShootCooldown: 1 * time.Second,
		Color:         color.RGBA{0, 255, 65, 255},
	})

	// Вражеская башня
	g.Towers = append(g.Towers, &Tower{
		Position:      Vector2{screenWidth - 50, screenHeight / 2},
		HP:            200,
		MaxHP:         200,
		Team:          "enemy",
		Range:         150,
		Damage:        20,
		ShootCooldown: 1 * time.Second,
		Color:         color.RGBA{255, 0, 110, 255},
	})
}

// Спавн врагов
func (g *Game) spawnEnemy() {
	if time.Since(g.LastSpawn) < time.Duration(2000-g.Player.Level*100)*time.Millisecond {
		return
	}

	var x float64
	if rand.Float64() > 0.5 {
		x = 0
	} else {
		x = screenWidth
	}

	enemyType := "normal"
	hp := 30 + g.Player.Level*10
	size := float32(12)
	speed := 1.0 + rand.Float64()
	enemyColor := color.RGBA{255, 0, 110, 255}

	if rand.Float64() > 0.7 {
		enemyType = "heavy"
		hp *= 2
		size = 18
		speed *= 0.7
		enemyColor = color.RGBA{255, 159, 0, 255}
	}

	enemy := &Enemy{
		Position: Vector2{x, rand.Float64() * screenHeight},
		HP:       hp,
		MaxHP:    hp,
		Size:     size,
		Speed:    speed,
		Type:     enemyType,
		Color:    enemyColor,
	}

	g.Enemies = append(g.Enemies, enemy)
	g.LastSpawn = time.Now()
}

// Использование способностей
func (g *Game) useAbility(key string) {
	ability, exists := g.Player.Abilities[key]
	if !exists || !ability.IsReady() {
		return
	}

	switch key {
	case "Q":
		g.cyberStrike()
	case "W":
		g.activateShield()
	case "E":
		g.teleport()
	}

	ability.Use()
}

func (g *Game) cyberStrike() {
	// Атака всех врагов в радиусе
	for _, enemy := range g.Enemies {
		distance := g.Player.Position.Sub(enemy.Position).Length()
		if distance < 200 {
			enemy.HP -= 50
			g.createParticles(enemy.Position, 10, color.RGBA{255, 0, 110, 255})
		}
	}
}

func (g *Game) activateShield() {
	g.Player.Shield = 50
}

func (g *Game) teleport() {
	g.Player.Position = g.Player.Target
	g.createParticles(g.Player.Position, 20, color.RGBA{0, 255, 65, 255})
}

// Создание частиц
func (g *Game) createParticles(pos Vector2, count int, particleColor color.RGBA) {
	for i := 0; i < count; i++ {
		particle := &Particle{
			Position: pos,
			Velocity: Vector2{
				X: (rand.Float64() - 0.5) * 10,
				Y: (rand.Float64() - 0.5) * 10,
			},
			Life:    30 + rand.Intn(20),
			MaxLife: 50,
			Color:   particleColor,
			Size:    3,
		}
		g.Particles = append(g.Particles, particle)
	}
}

// Обновление игрока
func (g *Game) updatePlayer() {
	if g.GameOver {
		return
	}

	// Движение к цели
	direction := g.Player.Target.Sub(g.Player.Position)
	distance := direction.Length()

	if distance > 5 {
		move := direction.Normalize().Mul(g.Player.Speed)
		g.Player.Position = g.Player.Position.Add(move)
	}

	// Границы экрана
	if g.Player.Position.X < float64(g.Player.Size) {
		g.Player.Position.X = float64(g.Player.Size)
	}
	if g.Player.Position.X > screenWidth-float64(g.Player.Size) {
		g.Player.Position.X = screenWidth - float64(g.Player.Size)
	}
	if g.Player.Position.Y < float64(g.Player.Size) {
		g.Player.Position.Y = float64(g.Player.Size)
	}
	if g.Player.Position.Y > screenHeight-float64(g.Player.Size) {
		g.Player.Position.Y = screenHeight - float64(g.Player.Size)
	}

	// Уменьшение щита
	if g.Player.Shield > 0 {
		g.Player.Shield--
	}
}

// Обновление врагов
func (g *Game) updateEnemies() {
	for i := len(g.Enemies) - 1; i >= 0; i-- {
		enemy := g.Enemies[i]

		// ИИ: движение к игроку
		direction := g.Player.Position.Sub(enemy.Position)
		distance := direction.Length()

		if distance > 0 {
			move := direction.Normalize().Mul(enemy.Speed)
			enemy.Position = enemy.Position.Add(move)
		}

		// Атака игрока
		if distance < 30 {
			damage := 10
			if enemy.Type == "heavy" {
				damage = 15
			}

			if g.Player.Shield > 0 {
				g.Player.Shield -= damage
			} else {
				g.Player.HP -= damage
			}

			// Убираем врага после атаки
			enemy.HP = 0
		}

		// Удаление мертвых врагов
		if enemy.HP <= 0 {
			points := 10
			if enemy.Type == "heavy" {
				points = 20
			}
			g.Score += points
			g.Player.Exp += 5

			g.createParticles(enemy.Position, 15, enemy.Color)
			g.Enemies = append(g.Enemies[:i], g.Enemies[i+1:]...)
		}
	}
}

// Обновление частиц
func (g *Game) updateParticles() {
	for i := len(g.Particles) - 1; i >= 0; i-- {
		particle := g.Particles[i]

		particle.Position = particle.Position.Add(particle.Velocity)
		particle.Velocity = particle.Velocity.Mul(0.95)
		particle.Life--

		if particle.Life <= 0 {
			g.Particles = append(g.Particles[:i], g.Particles[i+1:]...)
		}
	}
}

// Проверка повышения уровня
func (g *Game) checkLevelUp() {
	if g.Player.Exp >= g.Player.Level*20 {
		g.Player.Level++
		g.Player.Exp = 0
		g.Player.MaxHP += 20
		g.Player.HP = g.Player.MaxHP
		g.Player.Speed += 0.2
	}
}

// Обновление игры
func (g *Game) Update() error {
	if g.GameOver {
		// Рестарт игры на пробел
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			*g = *NewGame()
		}
		return nil
	}

	// Проверка на поражение
	if g.Player.HP <= 0 {
		g.GameOver = true
		return nil
	}

	// Обработка ввода
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		g.Player.Target = Vector2{float64(x), float64(y)}
	}

	// Способности
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		g.useAbility("Q")
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyW) {
		g.useAbility("W")
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		g.useAbility("E")
	}

	// Обновление игровых объектов
	g.updatePlayer()
	g.updateEnemies()
	g.updateParticles()
	g.spawnEnemy()
	g.checkLevelUp()

	return nil
}

// Отрисовка
func (g *Game) Draw(screen *ebiten.Image) {
	// Фон
	screen.Fill(color.RGBA{15, 15, 15, 255})

	// Сетка киберпанк
	for i := 0; i < screenWidth; i += 50 {
		vector.StrokeLine(screen, float32(i), 0, float32(i), screenHeight, 1, color.RGBA{0, 255, 65, 25}, false)
	}
	for i := 0; i < screenHeight; i += 50 {
		vector.StrokeLine(screen, 0, float32(i), screenWidth, float32(i), 1, color.RGBA{0, 255, 65, 25}, false)
	}

	// Башни
	for _, tower := range g.Towers {
		vector.DrawFilledRect(screen,
			float32(tower.Position.X-15), float32(tower.Position.Y-25),
			30, 50, tower.Color, false)

		// HP бар башни
		hpPercent := float32(tower.HP) / float32(tower.MaxHP)
		vector.DrawFilledRect(screen,
			float32(tower.Position.X-20), float32(tower.Position.Y-35),
			40, 6, color.RGBA{51, 51, 51, 255}, false)
		vector.DrawFilledRect(screen,
			float32(tower.Position.X-20), float32(tower.Position.Y-35),
			40*hpPercent, 6, tower.Color, false)
	}

	// Частицы
	for _, particle := range g.Particles {
		alpha := uint8(float32(particle.Life) / float32(particle.MaxLife) * 255)
		particleColor := color.RGBA{particle.Color.R, particle.Color.G, particle.Color.B, alpha}
		vector.DrawFilledCircle(screen,
			float32(particle.Position.X), float32(particle.Position.Y),
			particle.Size, particleColor, false)
	}

	// Враги
	for _, enemy := range g.Enemies {
		vector.DrawFilledCircle(screen,
			float32(enemy.Position.X), float32(enemy.Position.Y),
			enemy.Size, enemy.Color, false)

		// HP бар врага
		hpPercent := float32(enemy.HP) / float32(enemy.MaxHP)
		vector.DrawFilledRect(screen,
			float32(enemy.Position.X-15), float32(enemy.Position.Y-float64(enemy.Size)-10),
			30, 4, color.RGBA{51, 51, 51, 255}, false)
		vector.DrawFilledRect(screen,
			float32(enemy.Position.X-15), float32(enemy.Position.Y-float64(enemy.Size)-10),
			30*hpPercent, 4, color.RGBA{255, 0, 110, 255}, false)
	}

	// Игрок
	playerColor := color.RGBA{0, 255, 65, 255}
	if g.Player.Shield > 0 {
		playerColor = color.RGBA{0, 255, 255, 255}
		// Щит
		vector.StrokeCircle(screen,
			float32(g.Player.Position.X), float32(g.Player.Position.Y),
			g.Player.Size+5, 3, color.RGBA{0, 255, 255, 255}, false)
	}

	vector.DrawFilledCircle(screen,
		float32(g.Player.Position.X), float32(g.Player.Position.Y),
		g.Player.Size, playerColor, false)

	// HP бар игрока
	hpPercent := float32(g.Player.HP) / float32(g.Player.MaxHP)
	vector.DrawFilledRect(screen,
		float32(g.Player.Position.X-20), float32(g.Player.Position.Y+25),
		40, 6, color.RGBA{51, 51, 51, 255}, false)
	vector.DrawFilledRect(screen,
		float32(g.Player.Position.X-20), float32(g.Player.Position.Y+25),
		40*hpPercent, 6, color.RGBA{0, 255, 65, 255}, false)

	// UI
	if g.GameOver {
		ebitenutil.DebugPrintAt(screen, "GAME OVER", screenWidth/2-50, screenHeight/2-20)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Очки: %d", g.Score), screenWidth/2-40, screenHeight/2+10)
		ebitenutil.DebugPrintAt(screen, "Нажмите SPACE для рестарта", screenWidth/2-100, screenHeight/2+40)
	} else {
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("HP: %d/%d", g.Player.HP, g.Player.MaxHP), 10, 10)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Очки: %d", g.Score), 10, 30)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Уровень: %d", g.Player.Level), 10, 50)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Опыт: %d/%d", g.Player.Exp, g.Player.Level*20), 10, 70)

		// Кулдауны способностей
		y := 90
		for key, ability := range g.Player.Abilities {
			status := "Готово"
			if !ability.IsReady() {
				remaining := ability.MaxCooldown - time.Since(ability.LastUsed)
				status = fmt.Sprintf("%.1f сек", remaining.Seconds())
			}
			ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%s - %s: %s", key, ability.Name, status), 10, y)
			y += 20
		}

		// Инструкции
		ebitenutil.DebugPrintAt(screen, "Управление:", screenWidth-200, 10)
		ebitenutil.DebugPrintAt(screen, "Клик мыши - движение", screenWidth-200, 30)
		ebitenutil.DebugPrintAt(screen, "Q - Киберудар", screenWidth-200, 50)
		ebitenutil.DebugPrintAt(screen, "W - Щит", screenWidth-200, 70)
		ebitenutil.DebugPrintAt(screen, "E - Телепорт", screenWidth-200, 90)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	rand.Seed(time.Now().UnixNano())

	game := NewGame()

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Киберпанк MOBA на Go")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}

// go.mod файл:
/*
module cyberpunk-moba

go 1.21

require github.com/hajimehoshi/ebiten/v2 v2.6.0

require (
	github.com/ebitengine/purego v0.5.0 // indirect
	github.com/jezek/xgb v1.1.0 // indirect
	golang.org/x/exp v0.0.0-20190731235908-ec7cb31e5a56 // indirect
	golang.org/x/image v0.12.0 // indirect
	golang.org/x/mobile v0.0.0-20230922142353-e2f452493d57 // indirect
	golang.org/x/sync v0.3.0 // indirect
	golang.org/x/sys v0.12.0 // indirect
)
*/
