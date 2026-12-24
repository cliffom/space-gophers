# Playing Space Gophers

Stop the bugs before they reach your ship. Each time the formation reaches an edge it descends and turns around. It speeds up as you clear bugs. Aim ahead of the last few targets.

| Action | Keyboard | Standard controller |
| --- | --- | --- |
| Launch or retry | Enter | Start |
| Move | A / D or left / right | D-pad or left stick |
| Fire continuously | Hold Space | Hold bottom face button |
| Trigger pulse | Shift | Right face button |
| Pause or resume | P or Enter | Start |
| Show or hide help | H | Back / Select |
| Mute or unmute | M | Left face button |
| Request quit | Esc | Close the window |

During a game, **Esc** or a window close request freezes the action. Press **Y** to quit or **N** to return to the previous screen, including pause or help. The title screen, game-over screen and demo close immediately. To skip confirmation in every mode, run `go run ./cmd/space-gophers -confirm-quit=false`.

You can also hold the left mouse button to steer toward the pointer and fire. Right-click to use your pulse. Opening help freezes the action. Switching away from the window, even briefly, or a gap longer than 250 ms between frames pauses a live battle. Release any held controls before resuming.

The first standard controller keeps control until it disconnects. Unplugging it during a battle pauses the game. When connecting a controller or returning to the window, release held buttons and center the sticks before using them again.

On macOS, Turbo Graphics asks the system to send Back / Select presses immediately. This can disable system shortcuts tied to that button while you play.

## Surviving a wave

- **Cover** absorbs fire from both directions. Shoot a tunnel through a shelter or fire through a gap. Bugs can crush shelters as they descend. Clearing a wave restores all four.
- **Pulse** charges with eight bug hits during normal fire. Activate it to erase enemy shots already in flight and fire through shelters with twin beams for three seconds. Watch the blue bar count down.
- **Lives** start at three. An enemy shot costs one life and gives you two seconds of immunity. The game ends when you run out of lives or any bug reaches the base.
- **Waves** bring faster formations and more enemy fire. Your lives, score and stored charge carry forward. The best score lasts until you close the window.

## Points

| Target | Points |
| --- | ---: |
| Red bug | 100 |
| Gold bug | 75 |
| Purple bug | 50 |
| Turquoise bug | 25 |
| Passing saucer | 500 and a full pulse charge |

A full formation is worth 2,250 points before saucers.
