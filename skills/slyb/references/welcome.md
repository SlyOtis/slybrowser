# The welcome journey

The journey also gets one point for each of the six most active repositories, built in code from `slyb work get`, and one for the rest. Points from browsing carry figures counted by the browser: visits, pages, minutes in front of you and with developer tools, from the focus record in `~/.slyb/focus/`.

A journey covers one period, from the day's start (`--journey-start`, 00:00 by default) or a time the user picks. Each period's journey is stored under `~/.slyb/journeys/`; the browser and the period picker reuse a stored one (`--cached`) and only "Grow a new journey" or a plain `welcome refresh` writes a new summary. Every point carries one group suggestion, and every link in it adds itself to that group.
