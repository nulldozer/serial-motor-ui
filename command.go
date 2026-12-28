package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// These must match the firmware (motor-controller-pico, src/main.cpp).
const (
	stepsPerRev = 1600
	minRPM      = 0.1
	maxRPM      = 300
	maxSteps    = 1e9
)

type mode int

const (
	revolutions mode = iota
	steps
)

// moveCommand builds the G1 command for a move. rate is in RPM for
// revolutions and steps/s for steps; the firmware only takes RPM.
func moveCommand(m mode, amount, rate string) (string, error) {
	distance, err := parseNumber(amount)
	if err != nil {
		return "", fmt.Errorf("enter the number of %s", [...]string{"revolutions", "steps"}[m])
	}
	speed, err := parseNumber(rate)
	if err != nil {
		return "", fmt.Errorf("enter a rate")
	}

	word, stepCount, rpm := "R", distance*stepsPerRev, speed
	if m == steps {
		if distance != math.Trunc(distance) {
			return "", fmt.Errorf("steps must be a whole number")
		}
		word, stepCount, rpm = "S", distance, speed*60/stepsPerRev
	}
	if math.Abs(stepCount) > maxSteps {
		return "", fmt.Errorf("move too long")
	}
	if rpm < minRPM || rpm > maxRPM {
		if m == steps {
			return "", fmt.Errorf("rate must be %.3g to %d steps/s",
				minRPM*stepsPerRev/60, maxRPM*stepsPerRev/60)
		}
		return "", fmt.Errorf("rate must be %g to %d RPM", minRPM, maxRPM)
	}
	return fmt.Sprintf("G1 %s%s F%s", word, formatNumber(distance), formatNumber(rpm)), nil
}

func parseNumber(s string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err == nil && (math.IsNaN(v) || math.IsInf(v, 0)) {
		err = strconv.ErrRange
	}
	return v, err
}

func formatNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}
