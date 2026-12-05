# Game Rules

These are the first rules for the GoTron MVP. The game starts with two
players.

## Arena

-   The arena is a grid of 40 columns and 30 rows.
-   The top-left cell is at (0, 0).

## Starting positions

-   Player 1 starts at (5, 15), facing right.
-   Player 2 starts at (34, 15), facing left.

## Movement

-   Each player moves one cell per game tick.
-   The initial speed is 10 ticks per second.
-   Players can turn left or right, but cannot make a 180-degree turn.

## Collisions

A player dies when they:

-   Hit a wall.
-   Enter a cell that already contains a trail.
-   Enter the same cell as another player.

If two players collide head-on, both die. If two players enter the same
cell on the same tick, both die.

## Winning

-   If one player remains alive, that player wins.
-   If all players die on the same tick, the match is a draw.

## Disconnection

-   A player is considered disconnected after 10 seconds without
    communication from their client.
-   A disconnected player loses the match.
-   If both players disconnect, the match is a draw.
