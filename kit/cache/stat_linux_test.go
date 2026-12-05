package cache

import "testing"

const testWeakMagic = fuseMagic

func TestFilesystemsWhoseChangeTimeFollowsTheModTimeAreNotTrusted(t *testing.T) {
	for magic, weak := range map[int64]bool{fuseMagic: true, squashfsMagic: true, erofsMagic: true, isofsMagic: true, 0xef53: false, 0x01021994: false, 0x9123683e: false, 0x58465342: false} {
		if got := weakChangeTime(magic); got != weak {
			t.Errorf("weakChangeTime(%#x) = %v, want %v", magic, got, weak)
		}
	}
}
