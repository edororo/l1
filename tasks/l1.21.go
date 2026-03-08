package main

import "fmt"

type USB interface {
	ConnectUSB()
}

type TypeCDevice struct{}

func (t *TypeCDevice) ConnectTypeC() {
	fmt.Println("Подключение через TypeC")
}

type TypeCToUSBAdapter struct {
	device *TypeCDevice
}

func (a *TypeCToUSBAdapter) ConnectUSB() {
	fmt.Println("Адаптер TypeC на USB")
	a.device.ConnectTypeC()
}

func main() {
	typeCDevice := &TypeCDevice{}

	adapter := &TypeCToUSBAdapter{
		device: typeCDevice,
	}

	var usbDevice USB = adapter
	usbDevice.ConnectUSB()
}
