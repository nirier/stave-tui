package storage

import (
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"time"
)

func Load(path string, dst any) error {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst, json.RejectUnknownMembers(true), json.WithUnmarshalers(json.UnmarshalFunc(func(b []byte, d *time.Duration) error {
		var value string
		if err := json.Unmarshal(b, &value); err != nil {
			return err
		}
		n, err := time.ParseDuration(value)
		*d = n
		return err
	})))
}
func Save(path string, value any) error {
	b, err := json.Marshal(value, json.WithMarshalers(json.MarshalFunc(func(d time.Duration) ([]byte, error) { return json.Marshal(d.String()) })))
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".stave-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
