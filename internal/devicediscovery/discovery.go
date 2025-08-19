package devicediscovery

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync/atomic"
	"time"

	"tinygo.org/x/bluetooth"
)

type AutoDiscoveryService struct {
	Adapter      *bluetooth.Adapter
	DeviceName   string
	ScanInterval time.Duration
	ScanDuration time.Duration
	ctx          context.Context
	cancel       context.CancelFunc
	isConnected  atomic.Bool
}

func NewAutodiscoveryService(adapter *bluetooth.Adapter, deviceName string) *AutoDiscoveryService {
	ctx, cancel := context.WithCancel(context.Background())
	return &AutoDiscoveryService{
		Adapter:      adapter,
		DeviceName:   deviceName,
		ScanInterval: 5 * time.Minute,
		ScanDuration: 10 * time.Second,
		ctx:          ctx,
		cancel:       cancel,
	}
}

func (ads *AutoDiscoveryService) Start() <-chan bluetooth.Device {
	deviceDiscoveryChannel := make(chan bluetooth.Device)
	deviceDisconnected := make(chan struct{}, 1)

	go func() {
		for {
			foundDevice, err := ads.discoverDevice()
			if err != nil {
				log.Println("Discovery error:", err)
				time.Sleep(ads.ScanInterval)
				continue
			}

			device, err := ads.Adapter.Connect(foundDevice.Address, bluetooth.ConnectionParams{})
			if err != nil {
				log.Println("Failed to connect:", err)
				time.Sleep(ads.ScanInterval)
				continue
			}

			ads.Adapter.SetConnectHandler(func(device bluetooth.Device, connected bool) {
				ads.isConnected.Store(connected)
				if !connected {
					deviceDisconnected <- struct{}{}
				}
			})
			deviceDiscoveryChannel <- device
			<-deviceDisconnected
		}
	}()

	return deviceDiscoveryChannel
}

func (ads *AutoDiscoveryService) discoverDevice() (bluetooth.ScanResult, error) {
	found := make(chan bluetooth.ScanResult, 1)

	callback := func(a *bluetooth.Adapter, sr bluetooth.ScanResult) {
		if strings.Contains(sr.LocalName(), ads.DeviceName) {
			a.StopScan()
			found <- sr
		}
	}

	err := ads.Adapter.Scan(callback)
	if err != nil {
		return bluetooth.ScanResult{}, err
	}
	select {
	case device := <-found:
		return device, nil
	case <-time.After(ads.ScanDuration):
		ads.Adapter.StopScan()
		return bluetooth.ScanResult{}, fmt.Errorf("scan timeout, device not found")
	case <-ads.ctx.Done():
		ads.Adapter.StopScan()
		return bluetooth.ScanResult{}, fmt.Errorf("stopped by context")
	}
}
