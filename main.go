package main

import "fmt"

func initialize() (*Robot, error) {
	var useDefaultThresholds string
	fmt.Print("Do you want to use default thresholds? (yes/no): ")
	fmt.Scanln(&useDefaultThresholds)

	var robot *Robot
	var err error

	if useDefaultThresholds == "yes" || useDefaultThresholds == "y" {
		robot, err = NewRobot(NewRobotOptions())
	} else {
		var bulkyDimensionThreshold Centimeter
		var bulkyVolumeThreshold Centimeter
		var heavyMassThreshold Kilogram

		fmt.Print("Enter bulky dimension threshold (cm): ")
		fmt.Scanln(&bulkyDimensionThreshold)
		fmt.Print("Enter bulky volume threshold (cm^3): ")
		fmt.Scanln(&bulkyVolumeThreshold)
		fmt.Print("Enter heavy mass threshold (kg): ")
		fmt.Scanln(&heavyMassThreshold)

		options := NewRobotOptions().
			WithBulkyDimensionThreshold(bulkyDimensionThreshold).
			WithBulkyVolumeThreshold(bulkyVolumeThreshold).
			WithHeavyMassThreshold(heavyMassThreshold)

		robot, err = NewRobot(options)
	}

	if err != nil {
		return nil, err
	}

	fmt.Println("Robot initialized with the following thresholds:")
	fmt.Printf("Bulky Dimension Threshold: %.2f cm\n", robot.BulkyDimensionThreshold)
	fmt.Printf("Bulky Volume Threshold: %.2f cm^3\n", robot.BulkyVolumeThreshold)
	fmt.Printf("Heavy Mass Threshold: %.2f kg\n", robot.HeavyMassThreshold)
	return robot, nil
}

func loadItem(robot *Robot) {
	var width Centimeter
	var height Centimeter
	var length Centimeter
	var mass Kilogram
	fmt.Println("\nEnter item details to sort:...")
	fmt.Print("Enter item width (cm): ")
	fmt.Scanln(&width)
	fmt.Print("Enter item height (cm): ")
	fmt.Scanln(&height)
	fmt.Print("Enter item length (cm): ")
	fmt.Scanln(&length)
	fmt.Print("Enter item mass (kg): ")
	fmt.Scanln(&mass)

	stackType, err := robot.Sort(width, height, length, mass)
	if err != nil {
		fmt.Println("Error sorting item:", err)
	} else {
		fmt.Printf("Item sorted into: %s\n", stackType)
	}
}

func main() {
	fmt.Println("Starting Robot Sorting System...")
	// Ask the user if they want to use default thresholds or custom thresholds
	robot, err := initialize()
	if err != nil {
		fmt.Println("Failed to initialize robot:", err)
		return
	}

	for {

		loadItem(robot)

		var continueSorting string
		fmt.Print("Do you want to sort another item? (yes/no): ")
		fmt.Scanln(&continueSorting)
		if continueSorting != "yes" && continueSorting != "y" {
			break
		}
	}

	fmt.Println("Exiting Robot Sorting System. Goodbye!")
}
