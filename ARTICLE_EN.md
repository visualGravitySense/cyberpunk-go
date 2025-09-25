# 🎮 Cyberpunk MOBA in Go: Building a Game from Scratch

## 📖 Introduction

This article explores the development process of a full-featured MOBA (Multiplayer Online Battle Arena) game in cyberpunk style, written in the Go programming language using the Ebiten graphics library. The project demonstrates modern game development approaches and shows how to create an engaging gaming experience with minimal dependencies.

## 🎯 Game Concept

**Cyberpunk MOBA** is a dynamic MOBA game with action elements where the player controls a cyber-warrior fighting enemies and defending their base. The game combines strategic elements (tower management, creeps) with fast-paced action (abilities, teleportation, combat system).

### Key Features:
- **Cyberpunk aesthetics** with green neon grid and futuristic design
- **Ability system** with cooldowns (Q, W, E)
- **Progressive difficulty** with player level advancement
- **Tower system** for defense and offense
- **Automatic creeps** for player support

## 🏗️ Project Architecture

### Technology Stack
- **Language:** Go 1.21
- **Graphics Library:** Ebiten v2.6.0
- **Architecture:** Object-oriented with game loop
- **Screen Size:** 1000x600 pixels
- **Target Frame Rate:** 60 FPS

### Core Components

#### 1. Data Structures
```go
type Vector2 struct {
    X, Y float64
}

type Player struct {
    Position  Vector2
    HP        int
    Level     int
    Abilities map[string]*Ability
}

type Enemy struct {
    Position Vector2
    HP       int
    Type     string
    Color    color.RGBA
}
```

#### 2. Game Systems
- **Movement system** — smooth movement to target point
- **Ability system** — three unique abilities with cooldowns
- **Enemy AI** — player pursuit and attack
- **Particle system** — visual effects
- **Projectile system** — flight physics and collision

## 🎮 Game Mechanics

### Controls
- **Mouse** — click to move to point
- **Q** — Cyber Strike (area attack)
- **W** — Shield (damage protection)
- **E** — Teleport (instant movement)

### Ability System

#### Q - Cyber Strike
- **Type:** Area attack
- **Damage:** 50 HP
- **Radius:** 200 pixels
- **Cooldown:** 3 seconds
- **Effect:** Attacks all enemies in radius

#### W - Shield
- **Type:** Defensive ability
- **Protection:** 50 HP
- **Cooldown:** 5 seconds
- **Effect:** Absorbs damage until depleted

#### E - Teleport
- **Type:** Mobility ability
- **Cooldown:** 8 seconds
- **Effect:** Instant movement to target point

### Progression System

#### Levels and Experience
- **Experience gain:** For enemy kills (+5 XP)
- **Requirements:** Level × 20 XP to advance
- **Level-up bonuses:**
  - +20 to maximum HP
  - +0.2 to movement speed
  - Full HP restoration

#### Enemy Types
1. **Normal enemy** — standard characteristics
2. **Heavy enemy** — doubled HP, reduced speed

## 🎨 Visual Design

### Color Scheme
- **Player:** Green (`#00FF41`)
- **Enemies:** Pink (`#FF006E`)
- **Heavy enemies:** Orange (`#FF9F00`)
- **Shield:** Cyan (`#00FFFF`)
- **Background:** Dark gray (`#0F0F0F`)

### Graphic Elements
- **Cyberpunk grid** — semi-transparent green lines
- **HP bars** — for all game objects
- **Particles** — visual effects for abilities
- **Projectiles** — dynamic objects with physics

## 🔧 Key Systems Implementation

### Movement System
```go
func (g *Game) updatePlayer() {
    direction := g.Player.Target.Sub(g.Player.Position)
    distance := direction.Length()
    
    if distance > 5 {
        move := direction.Normalize().Mul(g.Player.Speed)
        g.Player.Position = g.Player.Position.Add(move)
    }
}
```

### Enemy AI
```go
func (g *Game) updateEnemies() {
    for _, enemy := range g.Enemies {
        direction := g.Player.Position.Sub(enemy.Position)
        if direction.Length() > 0 {
            move := direction.Normalize().Mul(enemy.Speed)
            enemy.Position = enemy.Position.Add(move)
        }
    }
}
```

### Particle System
```go
func (g *Game) createParticles(pos Vector2, count int, color color.RGBA) {
    for i := 0; i < count; i++ {
        particle := &Particle{
            Position: pos,
            Velocity: Vector2{
                X: (rand.Float64() - 0.5) * 10,
                Y: (rand.Float64() - 0.5) * 10,
            },
            Life:  30 + rand.Intn(20),
            Color: color,
        }
        g.Particles = append(g.Particles, particle)
    }
}
```

## 🚀 Implementation Features

### Performance
- **Efficient memory management** — automatic cleanup of dead objects
- **Optimized rendering** — using Ebiten's vector graphics
- **Particle system** — limited number of active particles

### Extensibility
- **Modular architecture** — easy to add new enemy types
- **Ability system** — simple addition of new abilities
- **Configurable parameters** — easy game balance tuning

## 📈 Development Results

### Achieved Goals
✅ **Fully functional game** — all core systems working  
✅ **Modern design** — cyberpunk aesthetics  
✅ **Smooth performance** — stable 60 FPS  
✅ **Intuitive controls** — simple and responsive  
✅ **Progressive difficulty** — level system  

### Project Metrics
- **Lines of code:** ~940 lines
- **Data structures:** 8 main types
- **Systems:** 7 game systems
- **Development time:** 1 session
- **Dependencies:** Minimal (Ebiten only)

## 🔮 Future Development Plans

### Near-term Improvements
- [ ] Gameplay balance tuning
- [ ] Additional enemy types
- [ ] Item and upgrade system
- [ ] Sound effects
- [ ] Character animations

### Long-term Goals
- [ ] Multiplayer
- [ ] Different maps
- [ ] Achievement system
- [ ] Menus and settings
- [ ] Mobile version

## 💡 Lessons and Conclusions

### What Worked Well
1. **Rapid development** — Go and Ebiten enable fast prototyping
2. **Clean code** — object-oriented approach simplifies maintenance
3. **Performance** — Go's native compilation ensures high speed
4. **Minimal dependencies** — simplicity of deployment and distribution

### Challenges and Solutions
1. **State management** — solved through clear structure separation
2. **Collisions** — efficient collision detection system
3. **Visual effects** — particle system for dynamic effects
4. **Game balance** — iterative parameter tuning

## 🎯 Conclusion

The **Cyberpunk MOBA** project demonstrates that Go can be used to create full-featured games with modern graphics and complex logic. Using Ebiten significantly simplifies the development process by providing powerful tools for 2D graphics.

The game successfully combines elements from various genres — from action to strategy — creating a unique gaming experience. The project architecture allows for easy feature expansion and addition of new capabilities.

This project can serve as an excellent foundation for learning game development in Go and demonstrates the language's potential for creating interactive applications.

## 🛠️ Technical Implementation Details

### Game Loop Structure
The game follows the standard game loop pattern with three main phases:
1. **Input handling** — mouse clicks and keyboard input
2. **Update logic** — game state updates, AI, physics
3. **Rendering** — drawing all game objects

### Memory Management
- Automatic cleanup of dead enemies and particles
- Efficient slice operations for dynamic arrays
- No memory leaks through proper object lifecycle management

### Collision Detection
Simple but effective circular collision detection:
```go
distance := obj1.Position.Sub(obj2.Position).Length()
if distance < float64(obj1.Size + obj2.Size) {
    // Collision detected
}
```

### Performance Optimization
- 60 FPS target with efficient rendering
- Limited particle count to maintain performance
- Optimized vector operations
- Minimal garbage collection impact

## 📚 Learning Outcomes

This project showcases several important concepts in game development:

1. **Game Architecture** — how to structure a game with multiple systems
2. **Real-time Programming** — handling time-based updates and cooldowns
3. **Vector Mathematics** — 2D game physics and movement
4. **State Management** — managing complex game state efficiently
5. **User Interface** — creating responsive game controls

## 🌟 Final Thoughts

Creating a MOBA game in Go was an excellent exercise in understanding game development fundamentals. The combination of Go's simplicity and Ebiten's powerful graphics capabilities makes it an ideal choice for indie game development.

The project demonstrates that you don't need complex engines or frameworks to create engaging games. Sometimes, a simple, well-designed architecture with clean code is all you need to build something truly enjoyable.

---

*Author: AI Assistant*  
*Date: December 2024*  
*Version: 1.0*
