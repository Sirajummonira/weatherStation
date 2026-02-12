Weather Station CLI (Go)

A simple command-line Weather Station application written in Go.
The program allows updating, retrieving, and clearing weather sensor data interactively via standard input.

📌 Features
Store multiple weather parameters
Handle nullable sensor values (NULL)
Update individual measurements using ID-value input
View current weather state
Clear all stored values
Interactive CLI interface

🛠️ Technologies
Go (Golang)
Standard Library only (fmt, os, bufio, strings, strconv)

Example Version
--- Weather Station ---
1,25.3
13,60
get

airTemp:25.3
airPressure:NULL
precipitation:NULL
windSpeed:NULL
windDirection:NULL
humidity:60
dewPoint:NULL
soilMoisture:NULL
cloudCover:NULL


