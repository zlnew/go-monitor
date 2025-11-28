package sys

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	lastEnergy     uint64
	lastEnergyTime time.Time
)

func ReadIntelRAPL() float64 {
	bin, err := os.ReadFile("/sys/class/powercap/intel-rapl/intel-rapl:0/energy_uj")
	if err != nil {
		log.Printf("intel_rapl: failed to read watt information: %v", err)
		return 0
	}

	energy, err := strconv.ParseUint(strings.TrimSpace(string(bin)), 10, 64)
	if err != nil {
		log.Printf("intel_rapl: failed to parse watt data %v", err)
		return 0
	}

	now := time.Now()

	if lastEnergy == 0 {
		lastEnergy = energy
		lastEnergyTime = now
		return 0
	}

	deltaEnergy := float64(energy-lastEnergy) / 1_000_000.0
	deltaTime := now.Sub(lastEnergyTime).Seconds()

	watt := deltaEnergy / deltaTime

	lastEnergy = energy
	lastEnergyTime = now

	return watt
}
