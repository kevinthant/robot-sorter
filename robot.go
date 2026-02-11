package main

import "errors"

type RobotOptions struct {
	BulkyDimensionThreshold Centimeter
	BulkyVolumeThreshold    Centimeter
	HeavyMassThreshold      Kilogram
}

func NewRobotOptions() *RobotOptions {
	return &RobotOptions{
		BulkyDimensionThreshold: DefaultBulkyDimensionThreshold,
		BulkyVolumeThreshold:    DefaultBulkyVolumeThreshold,
		HeavyMassThreshold:      DefaultHeavyMassThreshold,
	}
}

func (o *RobotOptions) WithBulkyDimensionThreshold(threshold Centimeter) *RobotOptions {
	o.BulkyDimensionThreshold = threshold
	return o
}

func (o *RobotOptions) WithBulkyVolumeThreshold(threshold Centimeter) *RobotOptions {
	o.BulkyVolumeThreshold = threshold
	return o
}

func (o *RobotOptions) WithHeavyMassThreshold(threshold Kilogram) *RobotOptions {
	o.HeavyMassThreshold = threshold
	return o
}

type Robot struct {
	BulkyDimensionThreshold Centimeter
	BulkyVolumeThreshold    Centimeter
	HeavyMassThreshold      Kilogram
}

func NewRobot(options *RobotOptions) (*Robot, error) {
	if options == nil {
		return nil, errors.New("options cannot be nil")
	}
	if options.BulkyDimensionThreshold <= 0 || options.BulkyVolumeThreshold <= 0 || options.HeavyMassThreshold <= 0 {
		return nil, errors.New("thresholds must be positive values greater than zero")
	}
	return &Robot{
		BulkyDimensionThreshold: options.BulkyDimensionThreshold,
		BulkyVolumeThreshold:    options.BulkyVolumeThreshold,
		HeavyMassThreshold:      options.HeavyMassThreshold,
	}, nil
}

func (r *Robot) Sort(width Centimeter, height Centimeter, length Centimeter, mass Kilogram) (StackType, error) {
	if width <= 0 || height <= 0 || length <= 0 || mass <= 0 {
		return "", errors.New("dimensions and mass must be non-negative values greater than zero")
	}

	isBulky := r.isBulky(width, height, length, mass)
	isHeavy := r.isHeavy(mass)

	if isBulky && isHeavy {
		return RejectedStack, nil
	} else if isBulky || isHeavy {
		return SpecialStack, nil
	} else {
		return StandardStack, nil
	}
}

func (r *Robot) isBulky(width Centimeter, height Centimeter, length Centimeter, mass Kilogram) bool {
	if width >= r.BulkyDimensionThreshold || height >= r.BulkyDimensionThreshold || length >= r.BulkyDimensionThreshold {
		return true
	}
	volume := width * height * length
	return volume >= r.BulkyVolumeThreshold
}

func (r *Robot) isHeavy(mass Kilogram) bool {
	return mass >= r.HeavyMassThreshold
}
