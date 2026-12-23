package codec

import "fmt"

func Sum8(data []byte) byte {
	var sum byte
	for _, value := range data {
		sum += value
	}
	return sum
}

func VerifySum8(data []byte, expected byte) error {
	actual := Sum8(data)
	if actual != expected {
		return fmt.Errorf("checksum mismatch: got 0x%02x, want 0x%02x",
			actual, expected)
	}
	return nil
}

func CRC16CCITT(data []byte) uint16 {
	crc := uint16(0xffff)
	for _, value := range data {
		crc ^= uint16(value) << 8
		for bit := 0; bit < 8; bit++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
