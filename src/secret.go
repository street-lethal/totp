package src

import (
	"encoding/base32"
	"encoding/json/v2"
	"os"
	"strings"
)

type Secret struct {
	Service string `json:"service"`
	User    string `json:"user"`
	Key     string `json:"key"`
}

func LoadFromFile(fileName string) (*[]Secret, error) {
	bin, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}

	var secrets []Secret
	if err := json.Unmarshal(bin, &secrets); err != nil {
		return nil, err
	}

	return &secrets, nil
}

func (s Secret) Base32() (*[]byte, error) {
	enc := base32.StdEncoding.WithPadding(base32.NoPadding)
	bin, err := enc.DecodeString(strings.ToUpper(s.Key))
	if err != nil {
		return nil, err
	}

	return &bin, err
}
