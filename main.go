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
	screenWidth  = 2000
	screenHeight = 1200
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

// Крип
type Crip struct {
	Position       Vector2
	Target         Vector2
	HP             int
	MaxHP          int
	Size           float32
	Speed          float64
	Team           string
	Damage         int
	AttackRange    float64
	LastAttack     time.Time
	AttackCooldown time.Duration
	Color          color.RGBA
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

// Стена
type Wall struct {
	Position Vector2
	Width    float64
	Height   float64
	Color    color.RGBA
}

// Вход/выход в стене
type WallGate struct {
	Position Vector2
	Width    float64
	Height   float64
	Color    color.RGBA
}

// Основная игровая структура
type Game struct {
	Player        *Player
	Enemies       []*Enemy
	Crips         []*Crip
	Towers        []*Tower
	Walls         []*Wall
	WallGates     []*WallGate
	Particles     []*Particle
	Projectiles   []*Projectile
	Score         int
	GameOver      bool
	LastSpawn     time.Time
	LastCripSpawn time.Time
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
		Enemies:       make([]*Enemy, 0),
		Crips:         make([]*Crip, 0),
		Towers:        make([]*Tower, 0),
		Walls:         make([]*Wall, 0),
		WallGates:     make([]*WallGate, 0),
		Particles:     make([]*Particle, 0),
		Projectiles:   make([]*Projectile, 0),
		Score:         0,
		GameOver:      false,
		LastSpawn:     time.Now(),
		LastCripSpawn: time.Now(),
	}

	// Инициализация башен
	game.initTowers()

	// Инициализация стен и лабиринтов
	game.initWalls()

	return game
}

func (g *Game) initTowers() {
	// Башня игрока
	g.Towers = append(g.Towers, &Tower{
		Position:      Vector2{100, screenHeight / 2},
		HP:            200,
		MaxHP:         200,
		Team:          "player",
		Range:         400,
		Damage:        25,
		ShootCooldown: 1 * time.Second,
		Color:         color.RGBA{0, 255, 65, 255},
	})

	// Вражеская башня
	g.Towers = append(g.Towers, &Tower{
		Position:      Vector2{screenWidth - 100, screenHeight / 2},
		HP:            200,
		MaxHP:         200,
		Team:          "enemy",
		Range:         400,
		Damage:        20,
		ShootCooldown: 1 * time.Second,
		Color:         color.RGBA{255, 0, 110, 255},
	})

	// Дополнительные башни
	// Башня игрока сверху
	g.Towers = append(g.Towers, &Tower{
		Position:      Vector2{screenWidth / 2, 100},
		HP:            150,
		MaxHP:         150,
		Team:          "player",
		Range:         350,
		Damage:        20,
		ShootCooldown: time.Duration(1.2 * float64(time.Second)),
		Color:         color.RGBA{0, 200, 100, 255},
	})

	// Башня врага снизу
	g.Towers = append(g.Towers, &Tower{
		Position:      Vector2{screenWidth / 2, screenHeight - 100},
		HP:            150,
		MaxHP:         150,
		Team:          "enemy",
		Range:         350,
		Damage:        18,
		ShootCooldown: time.Duration(1.2 * float64(time.Second)),
		Color:         color.RGBA{200, 0, 150, 255},
	})
}

func (g *Game) initWalls() {
	// Создаем лабиринт из стен с входами и выходами

	// Верхняя стена с входом посередине
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{0, 0},
		Width:    screenWidth/2 - 100,
		Height:   30,
		Color:    color.RGBA{100, 100, 100, 255},
	})
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{screenWidth/2 + 100, 0},
		Width:    screenWidth/2 - 100,
		Height:   30,
		Color:    color.RGBA{100, 100, 100, 255},
	})

	// Нижняя стена с входом посередине
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{0, screenHeight - 30},
		Width:    screenWidth/2 - 100,
		Height:   30,
		Color:    color.RGBA{100, 100, 100, 255},
	})
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{screenWidth/2 + 100, screenHeight - 30},
		Width:    screenWidth/2 - 100,
		Height:   30,
		Color:    color.RGBA{100, 100, 100, 255},
	})

	// Левая стена с входом посередине
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{0, 0},
		Width:    30,
		Height:   screenHeight/2 - 100,
		Color:    color.RGBA{100, 100, 100, 255},
	})
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{0, screenHeight/2 + 100},
		Width:    30,
		Height:   screenHeight/2 - 100,
		Color:    color.RGBA{100, 100, 100, 255},
	})

	// Правая стена с входом посередине
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{screenWidth - 30, 0},
		Width:    30,
		Height:   screenHeight/2 - 100,
		Color:    color.RGBA{100, 100, 100, 255},
	})
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{screenWidth - 30, screenHeight/2 + 100},
		Width:    30,
		Height:   screenHeight/2 - 100,
		Color:    color.RGBA{100, 100, 100, 255},
	})

	// Центральные стены для создания лабиринта
	// Горизонтальная стена в центре с проходами
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{200, screenHeight/2 - 15},
		Width:    300,
		Height:   30,
		Color:    color.RGBA{80, 80, 80, 255},
	})
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{screenWidth - 500, screenHeight/2 - 15},
		Width:    300,
		Height:   30,
		Color:    color.RGBA{80, 80, 80, 255},
	})

	// Вертикальная стена в центре с проходами
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{screenWidth/2 - 15, 200},
		Width:    30,
		Height:   300,
		Color:    color.RGBA{80, 80, 80, 255},
	})
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{screenWidth/2 - 15, screenHeight - 500},
		Width:    30,
		Height:   300,
		Color:    color.RGBA{80, 80, 80, 255},
	})

	// Дополнительные стены для усложнения лабиринта
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{screenWidth / 4, screenHeight / 4},
		Width:    200,
		Height:   20,
		Color:    color.RGBA{70, 70, 70, 255},
	})
	g.Walls = append(g.Walls, &Wall{
		Position: Vector2{3*screenWidth/4 - 200, 3 * screenHeight / 4},
		Width:    200,
		Height:   20,
		Color:    color.RGBA{70, 70, 70, 255},
	})

	// Создаем входы/выходы (проходы в стенах)
	g.WallGates = append(g.WallGates, &WallGate{
		Position: Vector2{screenWidth/2 - 50, 0},
		Width:    100,
		Height:   30,
		Color:    color.RGBA{0, 255, 0, 100},
	})
	g.WallGates = append(g.WallGates, &WallGate{
		Position: Vector2{screenWidth/2 - 50, screenHeight - 30},
		Width:    100,
		Height:   30,
		Color:    color.RGBA{0, 255, 0, 100},
	})
	g.WallGates = append(g.WallGates, &WallGate{
		Position: Vector2{0, screenHeight/2 - 50},
		Width:    30,
		Height:   100,
		Color:    color.RGBA{0, 255, 0, 100},
	})
	g.WallGates = append(g.WallGates, &WallGate{
		Position: Vector2{screenWidth - 30, screenHeight/2 - 50},
		Width:    30,
		Height:   100,
		Color:    color.RGBA{0, 255, 0, 100},
	})
}

// Проверка столкновения со стенами
func (g *Game) checkWallCollision(pos Vector2, size float64) bool {
	for _, wall := range g.Walls {
		if pos.X < wall.Position.X+wall.Width &&
			pos.X+size > wall.Position.X &&
			pos.Y < wall.Position.Y+wall.Height &&
			pos.Y+size > wall.Position.Y {
			return true
		}
	}
	return false
}

// Поиск пути вокруг стен
func (g *Game) findPathAroundWalls(start, target Vector2, size float64) Vector2 {
	// Если прямой путь свободен, идем напрямую
	if !g.checkWallCollision(target, size) {
		return target
	}

	// Пробуем обойти стену слева
	leftPath := Vector2{target.X - 100, target.Y}
	if !g.checkWallCollision(leftPath, size) {
		return leftPath
	}

	// Пробуем обойти стену справа
	rightPath := Vector2{target.X + 100, target.Y}
	if !g.checkWallCollision(rightPath, size) {
		return rightPath
	}

	// Пробуем обойти стену сверху
	topPath := Vector2{target.X, target.Y - 100}
	if !g.checkWallCollision(topPath, size) {
		return topPath
	}

	// Пробуем обойти стену снизу
	bottomPath := Vector2{target.X, target.Y + 100}
	if !g.checkWallCollision(bottomPath, size) {
		return bottomPath
	}

	// Если все пути заблокированы, идем к ближайшему проходу
	return g.findNearestGate(start)
}

// Поиск ближайшего прохода в стене
func (g *Game) findNearestGate(pos Vector2) Vector2 {
	if len(g.WallGates) == 0 {
		return pos
	}

	nearestGate := g.WallGates[0]
	minDistance := pos.Sub(Vector2{nearestGate.Position.X + nearestGate.Width/2, nearestGate.Position.Y + nearestGate.Height/2}).Length()

	for _, gate := range g.WallGates {
		gateCenter := Vector2{gate.Position.X + gate.Width/2, gate.Position.Y + gate.Height/2}
		distance := pos.Sub(gateCenter).Length()
		if distance < minDistance {
			minDistance = distance
			nearestGate = gate
		}
	}

	return Vector2{nearestGate.Position.X + nearestGate.Width/2, nearestGate.Position.Y + nearestGate.Height/2}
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

// Спавн крипов
func (g *Game) spawnCrips() {
	if time.Since(g.LastCripSpawn) < 2*time.Second {
		return
	}

	// Спавним крипа игрока слева
	playerCrip := &Crip{
		Position:       Vector2{100, screenHeight/2 + rand.Float64()*200 - 100},
		Target:         Vector2{screenWidth - 100, screenHeight / 2}, // Цель - вражеская башня
		HP:             40,
		MaxHP:          40,
		Size:           8,
		Speed:          2.0,
		Team:           "player",
		Damage:         15,
		AttackRange:    20,
		AttackCooldown: 2 * time.Second,
		Color:          color.RGBA{0, 255, 65, 255}, // Зеленый
	}
	g.Crips = append(g.Crips, playerCrip)

	// Спавним крипа врага справа
	enemyCrip := &Crip{
		Position:       Vector2{screenWidth - 100, screenHeight/2 + rand.Float64()*200 - 100},
		Target:         Vector2{100, screenHeight / 2}, // Цель - башня игрока
		HP:             40,
		MaxHP:          40,
		Size:           8,
		Speed:          2.0,
		Team:           "enemy",
		Damage:         15,
		AttackRange:    20,
		AttackCooldown: 2 * time.Second,
		Color:          color.RGBA{255, 0, 110, 255}, // Розовый
	}
	g.Crips = append(g.Crips, enemyCrip)

	// Дополнительные крипы
	// Крип игрока сверху
	topPlayerCrip := &Crip{
		Position:       Vector2{screenWidth/2 + rand.Float64()*200 - 100, 100},
		Target:         Vector2{screenWidth / 2, screenHeight - 100}, // Цель - вражеская башня снизу
		HP:             35,
		MaxHP:          35,
		Size:           7,
		Speed:          1.8,
		Team:           "player",
		Damage:         12,
		AttackRange:    18,
		AttackCooldown: time.Duration(2.2 * float64(time.Second)),
		Color:          color.RGBA{0, 200, 100, 255},
	}
	g.Crips = append(g.Crips, topPlayerCrip)

	// Крип врага снизу
	bottomEnemyCrip := &Crip{
		Position:       Vector2{screenWidth/2 + rand.Float64()*200 - 100, screenHeight - 100},
		Target:         Vector2{screenWidth / 2, 100}, // Цель - башня игрока сверху
		HP:             35,
		MaxHP:          35,
		Size:           7,
		Speed:          1.8,
		Team:           "enemy",
		Damage:         12,
		AttackRange:    18,
		AttackCooldown: time.Duration(2.2 * float64(time.Second)),
		Color:          color.RGBA{200, 0, 150, 255},
	}
	g.Crips = append(g.Crips, bottomEnemyCrip)

	g.LastCripSpawn = time.Now()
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
		newPosition := g.Player.Position.Add(move)

		// Проверяем столкновение со стенами
		if !g.checkWallCollision(newPosition, float64(g.Player.Size)) {
			g.Player.Position = newPosition
		}
	}

	// Границы экрана для большей карты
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

		// ИИ: движение к игроку с обходом стен
		targetPosition := g.findPathAroundWalls(enemy.Position, g.Player.Position, float64(enemy.Size))
		direction := targetPosition.Sub(enemy.Position)
		distance := direction.Length()

		if distance > 0 {
			move := direction.Normalize().Mul(enemy.Speed)
			newPosition := enemy.Position.Add(move)

			// Проверяем столкновение со стенами
			if !g.checkWallCollision(newPosition, float64(enemy.Size)) {
				enemy.Position = newPosition
			}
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

// Обновление крипов
func (g *Game) updateCrips() {
	for i := len(g.Crips) - 1; i >= 0; i-- {
		crip := g.Crips[i]

		// Поиск ближайшего вражеского крипа для боя
		var nearestEnemyCrip *Crip
		var nearestEnemyDistance float64 = crip.AttackRange + 1

		for _, otherCrip := range g.Crips {
			if otherCrip.Team != crip.Team {
				distance := crip.Position.Sub(otherCrip.Position).Length()
				if distance <= crip.AttackRange && distance < nearestEnemyDistance {
					nearestEnemyCrip = otherCrip
					nearestEnemyDistance = distance
				}
			}
		}

		// Если есть вражеский крип в радиусе атаки - сражаемся с ним
		if nearestEnemyCrip != nil && time.Since(crip.LastAttack) >= crip.AttackCooldown {
			// Атакуем вражеского крипа
			nearestEnemyCrip.HP -= crip.Damage
			crip.LastAttack = time.Now()
			g.createParticles(crip.Position, 5, crip.Color)

			// Создаем частицы на вражеском крипе
			g.createParticles(nearestEnemyCrip.Position, 3, nearestEnemyCrip.Color)
		} else {
			// Если нет врагов рядом - движемся к цели (башне) с обходом стен
			targetPosition := g.findPathAroundWalls(crip.Position, crip.Target, float64(crip.Size))
			direction := targetPosition.Sub(crip.Position)
			distance := direction.Length()

			if distance > 5 {
				move := direction.Normalize().Mul(crip.Speed)
				newPosition := crip.Position.Add(move)

				// Проверяем столкновение со стенами
				if !g.checkWallCollision(newPosition, float64(crip.Size)) {
					crip.Position = newPosition
				}
			}
		}

		// Атака цели (башни) только если нет вражеских крипов
		var targetTower *Tower
		if crip.Team == "player" {
			// Крип игрока атакует вражескую башню
			for _, tower := range g.Towers {
				if tower.Team == "enemy" {
					towerDistance := crip.Position.Sub(tower.Position).Length()
					if towerDistance <= crip.AttackRange {
						targetTower = tower
						break
					}
				}
			}
		} else {
			// Крип врага атакует башню игрока
			for _, tower := range g.Towers {
				if tower.Team == "player" {
					towerDistance := crip.Position.Sub(tower.Position).Length()
					if towerDistance <= crip.AttackRange {
						targetTower = tower
						break
					}
				}
			}
		}

		// Атакуем башню если в радиусе
		if targetTower != nil && time.Since(crip.LastAttack) >= crip.AttackCooldown {
			targetTower.HP -= crip.Damage
			crip.LastAttack = time.Now()
			g.createParticles(crip.Position, 5, crip.Color)
		}

		// Удаление мертвых крипов
		if crip.HP <= 0 {
			g.createParticles(crip.Position, 10, crip.Color)
			g.Crips = append(g.Crips[:i], g.Crips[i+1:]...)
		}
	}
}

// Обновление башен
func (g *Game) updateTowers() {
	for _, tower := range g.Towers {
		// Проверяем кулдаун стрельбы
		if time.Since(tower.LastShot) < tower.ShootCooldown {
			continue
		}

		var target *Vector2

		if tower.Team == "player" {
			// Башня игрока защищает игрока - стреляет только по врагам и крипам врага
			// Сначала врагов
			target = g.findNearestEnemy(tower.Position, tower.Range)
			if target == nil {
				// Затем крипов врага
				target = g.findNearestEnemyCrip(tower.Position, tower.Range)
			}
		} else if tower.Team == "enemy" {
			// Башня врага стреляет по игроку, врагам и крипам игрока
			// Сначала проверяем игрока
			distance := tower.Position.Sub(g.Player.Position).Length()
			if distance <= tower.Range {
				target = &g.Player.Position
			} else {
				// Затем врагов
				target = g.findNearestEnemy(tower.Position, tower.Range)
				if target == nil {
					// И наконец крипов игрока
					target = g.findNearestPlayerCrip(tower.Position, tower.Range)
				}
			}
		}

		if target != nil {
			// Создаем основной снаряд
			direction := target.Sub(tower.Position).Normalize()
			projectile := &Projectile{
				Position: Vector2{
					X: tower.Position.X,
					Y: tower.Position.Y - 20, // Стреляем немного выше башни
				},
				Velocity: direction.Mul(8), // Увеличиваем скорость снаряда
				Damage:   tower.Damage,
				Size:     4,
				Life:     200, // Увеличиваем время жизни снаряда
				Color:    tower.Color,
			}
			g.Projectiles = append(g.Projectiles, projectile)

			// Создаем дополнительные снаряды для большей карты
			if tower.Team == "player" {
				// Дополнительные снаряды игрока
				for i := 0; i < 2; i++ {
					angle := (float64(i) - 0.5) * 0.3 // Небольшой разброс
					rotatedDirection := Vector2{
						X: direction.X*math.Cos(angle) - direction.Y*math.Sin(angle),
						Y: direction.X*math.Sin(angle) + direction.Y*math.Cos(angle),
					}
					extraProjectile := &Projectile{
						Position: Vector2{
							X: tower.Position.X,
							Y: tower.Position.Y - 20,
						},
						Velocity: rotatedDirection.Mul(6),
						Damage:   tower.Damage / 2,
						Size:     2,
						Life:     150,
						Color:    color.RGBA{tower.Color.R, tower.Color.G, tower.Color.B, 180},
					}
					g.Projectiles = append(g.Projectiles, extraProjectile)
				}
			} else {
				// Дополнительные снаряды врага
				for i := 0; i < 3; i++ {
					angle := (float64(i) - 1) * 0.2
					rotatedDirection := Vector2{
						X: direction.X*math.Cos(angle) - direction.Y*math.Sin(angle),
						Y: direction.X*math.Sin(angle) + direction.Y*math.Cos(angle),
					}
					extraProjectile := &Projectile{
						Position: Vector2{
							X: tower.Position.X,
							Y: tower.Position.Y - 20,
						},
						Velocity: rotatedDirection.Mul(7),
						Damage:   tower.Damage / 3,
						Size:     2,
						Life:     120,
						Color:    color.RGBA{tower.Color.R, tower.Color.G, tower.Color.B, 160},
					}
					g.Projectiles = append(g.Projectiles, extraProjectile)
				}
			}

			tower.LastShot = time.Now()
		}
	}
}

// Поиск ближайшего врага в радиусе
func (g *Game) findNearestEnemy(position Vector2, towerRange float64) *Vector2 {
	var nearestEnemy *Enemy
	var nearestDistance float64 = towerRange + 1

	for _, enemy := range g.Enemies {
		distance := position.Sub(enemy.Position).Length()
		if distance <= towerRange && distance < nearestDistance {
			nearestEnemy = enemy
			nearestDistance = distance
		}
	}

	if nearestEnemy != nil {
		return &nearestEnemy.Position
	}
	return nil
}

// Поиск ближайшего крипа врага в радиусе
func (g *Game) findNearestEnemyCrip(position Vector2, towerRange float64) *Vector2 {
	var nearestCrip *Crip
	var nearestDistance float64 = towerRange + 1

	for _, crip := range g.Crips {
		if crip.Team == "enemy" {
			distance := position.Sub(crip.Position).Length()
			if distance <= towerRange && distance < nearestDistance {
				nearestCrip = crip
				nearestDistance = distance
			}
		}
	}

	if nearestCrip != nil {
		return &nearestCrip.Position
	}
	return nil
}

// Поиск ближайшего крипа игрока в радиусе
func (g *Game) findNearestPlayerCrip(position Vector2, towerRange float64) *Vector2 {
	var nearestCrip *Crip
	var nearestDistance float64 = towerRange + 1

	for _, crip := range g.Crips {
		if crip.Team == "player" {
			distance := position.Sub(crip.Position).Length()
			if distance <= towerRange && distance < nearestDistance {
				nearestCrip = crip
				nearestDistance = distance
			}
		}
	}

	if nearestCrip != nil {
		return &nearestCrip.Position
	}
	return nil
}

// Обновление снарядов
func (g *Game) updateProjectiles() {
	for i := len(g.Projectiles) - 1; i >= 0; i-- {
		projectile := g.Projectiles[i]

		// Движение снаряда
		projectile.Position = projectile.Position.Add(projectile.Velocity)
		projectile.Life--

		// Удаление снаряда если время жизни истекло
		if projectile.Life <= 0 {
			g.Projectiles = append(g.Projectiles[:i], g.Projectiles[i+1:]...)
			continue
		}

		// Проверка попадания в игрока, врагов и крипов игрока (снаряды вражеской башни)
		if projectile.Color.R == 255 && projectile.Color.G == 0 && projectile.Color.B == 110 {
			hit := false
			// Сначала проверяем попадание по игроку
			distance := projectile.Position.Sub(g.Player.Position).Length()
			if distance < float64(g.Player.Size+projectile.Size) {
				// Попадание по игроку
				if g.Player.Shield > 0 {
					g.Player.Shield -= projectile.Damage
				} else {
					g.Player.HP -= projectile.Damage
				}
				g.createParticles(projectile.Position, 8, projectile.Color)
				g.Projectiles = append(g.Projectiles[:i], g.Projectiles[i+1:]...)
				hit = true
			}
			// Если не попали по игроку, проверяем попадание по врагам
			if !hit {
				for _, enemy := range g.Enemies {
					distance := projectile.Position.Sub(enemy.Position).Length()
					if distance < float64(enemy.Size+projectile.Size) {
						// Попадание по врагу
						enemy.HP -= projectile.Damage
						g.createParticles(projectile.Position, 8, projectile.Color)
						g.Projectiles = append(g.Projectiles[:i], g.Projectiles[i+1:]...)
						hit = true
						break
					}
				}
			}
			// Если не попали по врагу, проверяем попадание по крипам игрока
			if !hit {
				for _, crip := range g.Crips {
					if crip.Team == "player" {
						distance := projectile.Position.Sub(crip.Position).Length()
						if distance < float64(crip.Size+projectile.Size) {
							// Попадание по крипу игрока
							crip.HP -= projectile.Damage
							g.createParticles(projectile.Position, 8, projectile.Color)
							g.Projectiles = append(g.Projectiles[:i], g.Projectiles[i+1:]...)
							hit = true
							break
						}
					}
				}
			}
			if hit {
				continue
			}
		}

		// Проверка попадания в врагов и крипов врага (снаряды башни игрока - НЕ стреляют по игроку)
		if projectile.Color.R == 0 && projectile.Color.G == 255 && projectile.Color.B == 65 {
			hit := false
			// Сначала проверяем попадание по врагам
			for _, enemy := range g.Enemies {
				distance := projectile.Position.Sub(enemy.Position).Length()
				if distance < float64(enemy.Size+projectile.Size) {
					// Попадание по врагу
					enemy.HP -= projectile.Damage
					g.createParticles(projectile.Position, 8, projectile.Color)
					g.Projectiles = append(g.Projectiles[:i], g.Projectiles[i+1:]...)
					hit = true
					break
				}
			}
			// Если не попали по врагу, проверяем попадание по крипам врага
			if !hit {
				for _, crip := range g.Crips {
					if crip.Team == "enemy" {
						distance := projectile.Position.Sub(crip.Position).Length()
						if distance < float64(crip.Size+projectile.Size) {
							// Попадание по крипу врага
							crip.HP -= projectile.Damage
							g.createParticles(projectile.Position, 8, projectile.Color)
							g.Projectiles = append(g.Projectiles[:i], g.Projectiles[i+1:]...)
							hit = true
							break
						}
					}
				}
			}
			if hit {
				continue
			}
		}

		// Удаление снарядов за границами экрана
		if projectile.Position.X < 0 || projectile.Position.X > screenWidth ||
			projectile.Position.Y < 0 || projectile.Position.Y > screenHeight {
			g.Projectiles = append(g.Projectiles[:i], g.Projectiles[i+1:]...)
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

// Атака вражеских башен
func (g *Game) attackEnemyTower(target Vector2) {
	// Проверяем, есть ли вражеская башня в радиусе атаки
	for _, tower := range g.Towers {
		if tower.Team == "enemy" {
			distance := g.Player.Position.Sub(tower.Position).Length()
			if distance <= 50 { // Радиус атаки игрока
				// Атакуем башню
				tower.HP -= 10 // Урон игрока
				g.createParticles(tower.Position, 8, color.RGBA{255, 255, 0, 255})

				// Если башня уничтожена
				if tower.HP <= 0 {
					g.Score += 100 // Бонус за уничтожение башни
					g.Player.Exp += 20
					g.createParticles(tower.Position, 20, color.RGBA{255, 0, 0, 255})
				}
				break
			}
		}
	}
}

// Проверка победы
func (g *Game) checkVictory() bool {
	// Проверяем, есть ли вражеские башни
	for _, tower := range g.Towers {
		if tower.Team == "enemy" && tower.HP > 0 {
			return false
		}
	}
	return true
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

	// Проверка на победу
	if g.checkVictory() {
		g.GameOver = true
		return nil
	}

	// Обработка ввода
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		g.Player.Target = Vector2{float64(x), float64(y)}
	}

	// Атака вражеских башен правой кнопкой мыши
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		x, y := ebiten.CursorPosition()
		g.attackEnemyTower(Vector2{float64(x), float64(y)})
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
	g.updateCrips()
	g.updateTowers()
	g.updateProjectiles()
	g.updateParticles()
	g.spawnEnemy()
	g.spawnCrips()
	g.checkLevelUp()

	return nil
}

// Отрисовка
func (g *Game) Draw(screen *ebiten.Image) {
	// Фон
	screen.Fill(color.RGBA{15, 15, 15, 255})

	// Сетка киберпанк для большей карты
	for i := 0; i < screenWidth; i += 100 {
		vector.StrokeLine(screen, float32(i), 0, float32(i), screenHeight, 1, color.RGBA{0, 255, 65, 25}, false)
	}
	for i := 0; i < screenHeight; i += 100 {
		vector.StrokeLine(screen, 0, float32(i), screenWidth, float32(i), 1, color.RGBA{0, 255, 65, 25}, false)
	}

	// Стены
	for _, wall := range g.Walls {
		vector.DrawFilledRect(screen,
			float32(wall.Position.X), float32(wall.Position.Y),
			float32(wall.Width), float32(wall.Height), wall.Color, false)
	}

	// Входы/выходы в стенах
	for _, gate := range g.WallGates {
		vector.DrawFilledRect(screen,
			float32(gate.Position.X), float32(gate.Position.Y),
			float32(gate.Width), float32(gate.Height), gate.Color, false)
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

	// Снаряды
	for _, projectile := range g.Projectiles {
		vector.DrawFilledCircle(screen,
			float32(projectile.Position.X), float32(projectile.Position.Y),
			projectile.Size, projectile.Color, false)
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

	// Крипы
	for _, crip := range g.Crips {
		vector.DrawFilledCircle(screen,
			float32(crip.Position.X), float32(crip.Position.Y),
			crip.Size, crip.Color, false)

		// HP бар крипа
		hpPercent := float32(crip.HP) / float32(crip.MaxHP)
		vector.DrawFilledRect(screen,
			float32(crip.Position.X-10), float32(crip.Position.Y-float64(crip.Size)-8),
			20, 3, color.RGBA{51, 51, 51, 255}, false)
		vector.DrawFilledRect(screen,
			float32(crip.Position.X-10), float32(crip.Position.Y-float64(crip.Size)-8),
			20*hpPercent, 3, crip.Color, false)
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
		if g.Player.HP <= 0 {
			ebitenutil.DebugPrintAt(screen, "GAME OVER", screenWidth/2-50, screenHeight/2-20)
			ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Очки: %d", g.Score), screenWidth/2-40, screenHeight/2+10)
			ebitenutil.DebugPrintAt(screen, "Нажмите SPACE для рестарта", screenWidth/2-100, screenHeight/2+40)
		} else {
			ebitenutil.DebugPrintAt(screen, "ПОБЕДА!", screenWidth/2-40, screenHeight/2-20)
			ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Очки: %d", g.Score), screenWidth/2-40, screenHeight/2+10)
			ebitenutil.DebugPrintAt(screen, "Нажмите SPACE для рестарта", screenWidth/2-100, screenHeight/2+40)
		}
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
		ebitenutil.DebugPrintAt(screen, "ЛКМ - движение", screenWidth-200, 30)
		ebitenutil.DebugPrintAt(screen, "ПКМ - атака башен", screenWidth-200, 50)
		ebitenutil.DebugPrintAt(screen, "Q - Киберудар", screenWidth-200, 70)
		ebitenutil.DebugPrintAt(screen, "W - Щит", screenWidth-200, 90)
		ebitenutil.DebugPrintAt(screen, "E - Телепорт", screenWidth-200, 110)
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
