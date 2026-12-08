package ata

type ATACommand struct {
	Command  uint8
	Features uint8
	LBALow   uint8
	LBAMid   uint8
	LBAHigh  uint8
	Device   uint8
}
