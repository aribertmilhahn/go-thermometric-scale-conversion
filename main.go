package main

import "fmt"

const waterBoilingTempCelcius = 100

func main() {

	var waterBoilingTempKelvin = waterBoilingTempCelcius + 273
	fmt.Printf("The water's boiling temperature in Celsius is %d and in Kelvin is %d", waterBoilingTempCelcius, waterBoilingTempKelvin)

}
