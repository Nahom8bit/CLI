package shared

func SplitLayout(w, h int) (chatW, chatH, editW, editH, termW, termH int) {
	// Basic 50/50 split for now
	// This can be made more sophisticated later
	chatW = w / 2
	chatH = h
	editW = w / 2
	editH = h / 2
	termW = w / 2
	termH = h / 2
	return
}
