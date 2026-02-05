package main

import "bufio"
import	"fmt"
import	"os"
import	"strconv"
import	"strings"



type WeatherState struct {

	
	AirTemp       *float64  
	AirPressure   *float64 
	Precipitation *float64 
	WindSpeed     *float64 
	WindDirection *float64 
	Humidity      *float64 
	DewPoint      *float64 
	SoilMoisture  *float64 
	CloudCover    *float64 
}

func printValue(name string, value *float64) {
	fmt.Printf("%s:", name)
	
	if value == nil {
		fmt.Println("NULL")
	} else {
		fmt.Printf("%g\n", *value )
	}
}

func printState(ws *WeatherState) {
	printValue("airTemp", ws.AirTemp)
	printValue("airPressure", ws.AirPressure)
	printValue("precipitation", ws.Precipitation)
	printValue("windSpeed", ws.WindSpeed)
	printValue("windDirection", ws.WindDirection)
	printValue("humidity", ws.Humidity)
	printValue("dewPoint", ws.DewPoint)
	printValue("soilMoisture", ws.SoilMoisture)
	printValue("cloudCover", ws.CloudCover)
}


func clearState(ws *WeatherState) {
	ws.AirTemp = nil
	ws.AirPressure = nil
	ws.Precipitation = nil
	ws.WindSpeed = nil
	ws.WindDirection = nil
	ws.Humidity = nil
	ws.DewPoint = nil
	ws.SoilMoisture = nil
	ws.CloudCover = nil
}
func updateState(ws *WeatherState, line string) {

	pass := strings.Split(line, ",")
	if len(pass) != 2 { return }
	id, err := strconv.Atoi(pass[0])
	if err != nil { return }
	var value *float64
	if pass[1] != "NULL" {
		valFloat, err := strconv.ParseFloat(pass[1], 64)
		if err != nil { return }
		value = &valFloat
	}
	switch id {
	case 1: ws.AirTemp = value
	case 2: ws.AirPressure = value
	case 7: ws.Precipitation = value
	case 11: ws.WindSpeed = value
	case 12: ws.WindDirection = value
	case 13: ws.Humidity = value
	case 14: ws.DewPoint = value
	case 15: ws.SoilMoisture = value
	case 22: ws.CloudCover = value
	}
}

func main() {
	fmt.Println("--- Weather Station ---")
	var state WeatherState 

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())

		switch {
		case input == "get":
			
			printState(&state)

		case input == "clear":
			clearState(&state)

		case input == "exit":
			fmt.Println("Exiting...")
			return

		case strings.Contains(input, ","):
			updateState(&state, input)
		}
	}
}
