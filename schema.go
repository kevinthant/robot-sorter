package main

type Centimeter float64
type Kilogram float64
type StackType string

const (
	StandardStack StackType = "Standard"
	SpecialStack  StackType = "Special"
	RejectedStack StackType = "Rejected"
)

const DefaultBulkyDimensionThreshold Centimeter = 150
const DefaultBulkyVolumeThreshold Centimeter = 1000000
const DefaultHeavyMassThreshold Kilogram = 20
