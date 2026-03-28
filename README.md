## Desction 

This project is a small physics engine to be able to simuate and render particle's in the terminal so I can simulate coffee steam ☕️. Particle simulation is used render many things like steam, heat, smoke/fire. 

This system is made up of a small collection of particles represented as objects that are created, updated, and deleted based on certian rules. Each particle is a simple data object that stores it's postion, velocity, and lifespan. The entire system is made up of 4 main components:

* A particle pool to store all the current particles to render on the screen
* An emitter which spawn's N amount of particles each frame
* An updater which runs every frame to move, age, apply forces, and remove dead particles from the pool
* A renerder to draw each particle on the screen
