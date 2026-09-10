package services

import (
//	"encoding/json"
//	"fmt"
	"strconv"
)

func StrToUint(str string) (uint, error) {
  // Convert string to uint64 first
	// Base 10, 64-bit size
	u64, err := strconv.ParseUint(str, 10, 64)
	if err != nil {
		return 0, err
	}

	// Explicitly convert the uint64 to a uint
	// Note: The size of uint is implementation defined (either 32 or 64 bits)
	// You may lose data if the number is too large for the target uint type
	// on a 32-bit system
	u := uint(u64)
  return u, err
}
