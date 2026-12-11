package main

import "testing"

func TestStoragePointer(t *testing.T) {
	for _, s := range []string{"[Storage]\nBackupFolder=H:\\Larp backups\n", "[Storage]\r\nBackupFolder=H:\\Larp backups\r\n"} {
		p, e := parseStoragePointer(s)
		if e != nil || p != "H:\\Larp backups" {
			t.Fatal(p, e)
		}
	}
	for _, s := range []string{"", "[Storage]\nBackupFolder=", "[Storage]\nBackupFolder=x\nextra", "[Storage]\nBackupFolder=x\x00"} {
		if _, e := parseStoragePointer(s); e == nil {
			t.Fatal(s)
		}
	}
}
