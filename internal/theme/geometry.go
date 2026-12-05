package theme

// The contract's geometry, in points. The generated test compares these
// against docs/design/contract.json, and the views read the same names, so a
// number can only change in the contract.
const (
	// MinRowHeight is the smallest row in the settings pages; a two-line row
	// with a description sits on it.
	MinRowHeight int = 44
	// SubRowHeight is a row that belongs to the one above it.
	SubRowHeight int = 44
	// SidebarWidth is the settings window's source list.
	SidebarWidth int = 208
	// BreakFieldRadius is the break field's corner when it does not fill the
	// screen; the screenshot tests cut the same corners.
	BreakFieldRadius int = 20
	// BreakMarkSize is the cool moon in the break window.
	BreakMarkSize int = 48
)
