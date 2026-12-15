package flatpakinfo

import "testing"

const remoteInfoLog = `        ID: com.obsproject.Studio
       Ref: app/com.obsproject.Studio/x86_64/stable
      Arch: x86_64
    Branch: stable
   Version: 33.0.1
   License: GPL-2.0-or-later
Collection: org.flathub.Stable
  Download: 141.0 MB
 Installed: 380.4 MB
   Runtime: org.kde.Platform/x86_64/6.10
    Commit: c3
    Parent: c2
   Subject: Update to 33.0.1
      Date: 2026-10-29 10:00:00 +0000
   History:

    Commit: c2
   Subject: Rebuild
      Date: 2026-10-25 10:00:00 +0000

    Commit: c1
   Subject: Update to 32.2.2
      Date: 2026-08-15 10:00:00 +0000
`

func TestParse(t *testing.T) {
	head, hist := Parse([]byte(remoteInfoLog))
	if head["Version"] != "33.0.1" || head["Commit"] != "c3" {
		t.Fatalf("head = %v", head)
	}
	if len(hist) != 2 || hist[0]["Commit"] != "c2" || hist[1]["Commit"] != "c1" {
		t.Fatalf("history = %v", hist)
	}
	if ParseDate(hist[1]["Date"]).Year() != 2026 {
		t.Fatal("date not parsed")
	}
}
