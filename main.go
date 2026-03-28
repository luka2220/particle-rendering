package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// fmt.Println("Coffee")

	// cup := `
	// 	     _____________
	// 	    <_____________> ___
	// 	    |             |/ _ \
	// 	    |               | | |
	// 	    |               |_| |
	// 	 ___|             |\___/
	// 	/    \___________/    \
	// 	\_____________________/`

	// fmt.Println(cup)

	// Listen for signal interrupt
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT)
	go func() {
		<-c
		fmt.Print("\x1b[?25h") // Restore the cursor on function exit
		os.Exit(0)
	}()

	// GLOBAL_STEAM_CHARS := [10]string{" ", ".", "·", ":", "░", "▒", "▓", "○", "◌", "●"}
	const CHAR_PARTICLE = "●"
	particle_pool := make([]Particle, 0)

	last_tick := time.Now()

	for {
		now := time.Now()
		delta := now.Sub(last_tick)

		Emitter(&particle_pool, delta.Seconds())
		Renderer(&particle_pool)

		last_tick = now
	}
}

// -------------------------- Particle --------------------------

type Particle struct {
	// Position of the particle
	X int
	Y int

	// Speed of the particle
	VX uint
	VY uint

	// Lifetime of the particle
	Age      uint
	Lifespan uint // i.e 60-140 frames
}

func SpawnParticles() []Particle {
	particles := make([]Particle, 1000)

	for i := range particles {
		particle := &particles[i]
		*particle = Particle{
			X:   rand.IntN(100),
			Y:   rand.IntN(100),
			VX:  uint(rand.IntN(10)),
			VY:  uint(rand.IntN(10)),
			Age: 0,
		}
	}

	return particles
}

// -------------------------- Emitter --------------------------

func Emitter(pool *[]Particle, delta float64) {
	// delta_ms := delta * 1000
	// if delta_ms > 0.1 {
	// 	// Emit new particles
	// 	new_particles := SpawnParticles()
	// 	*pool = append(*pool, new_particles...)
	// }

	new_particles := SpawnParticles()
	*pool = append(*pool, new_particles...)
}

// -------------------------- Renderer --------------------------

func Renderer(pool *[]Particle) {
	fmt.Print("\x1b[?25l")       // Hide cursor
	fmt.Print("\x1b[2J\x1b[H")   // Clear the screen
	defer fmt.Print("\x1b[?25h") // Restore the cursor on function exit

	const CHAR_PARTICLE = "●"

	for _, particle := range *pool {
		fmt.Println(GetRedBold(CHAR_PARTICLE, particle.X, particle.Y))
	}
}
