package collector

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"

	"go/monitor/internal/core"
)

var (
	lastRx      uint64
	lastTx      uint64
	lastNetTime time.Time
)

func getNetworkBytes() (rx, tx uint64) {
	file, err := os.Open("/proc/net/dev")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.Contains(line, "bytes") {
			continue
		}

		parts := strings.Fields(strings.ReplaceAll(line, ":", " "))

		if len(parts) < 10 {
			continue
		}

		iface := parts[0]
		if iface == "lo" {
			continue
		}

		rxBytes, _ := strconv.ParseUint(parts[1], 10, 64)
		txBytes, _ := strconv.ParseUint(parts[9], 10, 64)

		rx += rxBytes
		tx += txBytes
	}

	return
}

func getNetworkSpeed() (rxBps, txBps float64) {
	rx, tx := getNetworkBytes()
	now := time.Now()

	if lastNetTime.IsZero() {
		lastRx, lastTx = rx, tx
		lastNetTime = now
		return
	}

	deltaTime := now.Sub(lastNetTime).Seconds()
	if deltaTime <= 0 {
		return
	}

	rxBps = float64(rx-lastRx) / deltaTime
	txBps = float64(tx-lastTx) / deltaTime

	lastRx, lastTx = rx, tx
	lastNetTime = now

	return
}

func getNetInfo() core.NetInfo {
	rx, tx := getNetworkSpeed()

	rxBytes := uint64(rx)
	txBytes := uint64(tx)

	return core.NetInfo{
		RxBytes: rxBytes,
		TxBytes: txBytes,
	}
}
