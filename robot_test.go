package main

import (
	"testing"
)

func TestNewRobot(t *testing.T) {
	tests := []struct {
		name        string
		options     *RobotOptions
		expectedErr bool
	}{
		{
			name:        "nil options",
			options:     nil,
			expectedErr: true,
		},
		{
			name: "negative bulky dimension threshold",
			options: &RobotOptions{
				BulkyDimensionThreshold: -1,
				BulkyVolumeThreshold:    100,
				HeavyMassThreshold:      20,
			},
			expectedErr: true,
		},
		{
			name: "negative bulky volume threshold",
			options: &RobotOptions{
				BulkyDimensionThreshold: 150,
				BulkyVolumeThreshold:    -1,
				HeavyMassThreshold:      20,
			},
			expectedErr: true,
		},
		{
			name: "negative heavy mass threshold",
			options: &RobotOptions{
				BulkyDimensionThreshold: 150,
				BulkyVolumeThreshold:    1000000,
				HeavyMassThreshold:      -1,
			},
			expectedErr: true,
		},
		{
			name: "valid options",
			options: &RobotOptions{
				BulkyDimensionThreshold: 150,
				BulkyVolumeThreshold:    1000000,
				HeavyMassThreshold:      20,
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewRobot(tt.options)
			if (err != nil) != tt.expectedErr {
				t.Errorf("NewRobot() error = %v, expectedErr %v", err, tt.expectedErr)
			}
		})
	}
}

func TestRobot_Sort(t *testing.T) {
	// Initialize robot with known thresholds
	opts := &RobotOptions{
		BulkyDimensionThreshold: 150,
		BulkyVolumeThreshold:    1000000,
		HeavyMassThreshold:      20,
	}
	robot, err := NewRobot(opts)
	if err != nil {
		t.Fatalf("Failed to create robot: %v", err)
	}

	tests := []struct {
		name          string
		width         Centimeter
		height        Centimeter
		length        Centimeter
		mass          Kilogram
		expectedStack StackType
		expectedErr   bool
	}{
		// Validation Failures
		{
			name:        "negative width",
			width:       -1,
			height:      10,
			length:      10,
			mass:        10,
			expectedErr: true,
		},
		{
			name:        "negative height",
			width:       10,
			height:      -1,
			length:      10,
			mass:        10,
			expectedErr: true,
		},
		{
			name:        "negative length",
			width:       10,
			height:      10,
			length:      -1,
			mass:        10,
			expectedErr: true,
		},
		{
			name:        "negative mass",
			width:       10,
			height:      10,
			length:      10,
			mass:        -1,
			expectedErr: true,
		},

		// Standard Stack Cases
		{
			name:          "standard item",
			width:         10,
			height:        10,
			length:        10,
			mass:          10,
			expectedStack: StandardStack,
			expectedErr:   false,
		},
		{
			name:          "boundary standard dimension (149)",
			width:         149,
			height:        10,
			length:        10,
			mass:          10,
			expectedStack: StandardStack,
			expectedErr:   false,
		},
		{
			name:          "boundary standard volume (999,999)",
			width:         100,
			height:        100,
			length:        99.9,
			mass:          10,
			expectedStack: StandardStack,
			expectedErr:   false,
		},
		{
			name:          "boundary standard mass (19.9)",
			width:         10,
			height:        10,
			length:        10,
			mass:          19.9,
			expectedStack: StandardStack,
			expectedErr:   false,
		},

		// Special Stack Cases (Bulky OR Heavy)
		{
			name:          "bulky width (150)",
			width:         150,
			height:        10,
			length:        10,
			mass:          10,
			expectedStack: SpecialStack,
			expectedErr:   false,
		},
		{
			name:          "bulky height (150)",
			width:         10,
			height:        150,
			length:        10,
			mass:          10,
			expectedStack: SpecialStack,
			expectedErr:   false,
		},
		{
			name:          "bulky length (150)",
			width:         10,
			height:        10,
			length:        150,
			mass:          10,
			expectedStack: SpecialStack,
			expectedErr:   false,
		},
		{
			name:          "bulky volume (1,000,000)",
			width:         100,
			height:        100,
			length:        100,
			mass:          10,
			expectedStack: SpecialStack,
			expectedErr:   false,
		},
		{
			name:          "heavy mass (20)",
			width:         10,
			height:        10,
			length:        10,
			mass:          20,
			expectedStack: SpecialStack,
			expectedErr:   false,
		},

		// Rejected Stack Cases (Bulky AND Heavy)
		{
			name:          "bulky dimension and heavy",
			width:         150,
			height:        10,
			length:        10,
			mass:          20,
			expectedStack: RejectedStack,
			expectedErr:   false,
		},
		{
			name:          "bulky volume and heavy",
			width:         100,
			height:        100,
			length:        100,
			mass:          20,
			expectedStack: RejectedStack,
			expectedErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stack, err := robot.Sort(tt.width, tt.height, tt.length, tt.mass)
			if (err != nil) != tt.expectedErr {
				t.Errorf("Sort() error = %v, expectedErr %v", err, tt.expectedErr)
				return
			}
			if !tt.expectedErr && stack != tt.expectedStack {
				t.Errorf("Sort() stack = %v, expected %v", stack, tt.expectedStack)
			}
		})
	}
}
