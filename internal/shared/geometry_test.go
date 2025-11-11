package shared

import "testing"

func TestSplitLayout(t *testing.T) {
	testCases := []struct {
		name                                  string
		w, h                                  int
		expChatW, expChatH, expEditW, expEditH, expTermW, expTermH int
	}{
		{
			name: "100x100",
			w:    100, h: 100,
			expChatW: 50, expChatH: 100,
			expEditW: 50, expEditH: 50,
			expTermW: 50, expTermH: 50,
		},
		{
			name: "200x150",
			w:    200, h: 150,
			expChatW: 100, expChatH: 150,
			expEditW: 100, expEditH: 75,
			expTermW: 100, expTermH: 75,
		},
		{
			name: "odd dimensions",
			w:    101, h: 101,
			expChatW: 50, expChatH: 101,
			expEditW: 50, expEditH: 50,
			expTermW: 50, expTermH: 50,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			chatW, chatH, editW, editH, termW, termH := SplitLayout(tc.w, tc.h)
			if chatW != tc.expChatW || chatH != tc.expChatH ||
				editW != tc.expEditW || editH != tc.expEditH ||
				termW != tc.expTermW || termH != tc.expTermH {
				t.Errorf("SplitLayout(%d, %d) = (%d, %d, %d, %d, %d, %d), want (%d, %d, %d, %d, %d, %d)",
					tc.w, tc.h,
					chatW, chatH, editW, editH, termW, termH,
					tc.expChatW, tc.expChatH, tc.expEditW, tc.expEditH, tc.expTermW, tc.expTermH)
			}
		})
	}
}
