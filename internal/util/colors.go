package utils

// ANSI color codes - Custom dark color scheme
const (
	ColorReset = "\033[0m"

	// Foreground colors - darker shades
	ColorCoral      = "\033[38;5;167m" // Dark coral
	ColorTeal       = "\033[38;5;30m"  // Dark teal
	ColorLavender   = "\033[38;5;98m"  // Dark lavender
	ColorAmber      = "\033[38;5;172m" // Dark amber
	ColorSlate      = "\033[38;5;60m"  // Dark slate blue
	ColorMint       = "\033[38;5;71m"  // Dark mint
	ColorRose       = "\033[38;5;132m" // Dark rose
	ColorSage       = "\033[38;5;65m"  // Dark sage
	ColorPeriwinkle = "\033[38;5;62m"  // Dark periwinkle
	ColorApricot    = "\033[38;5;173m" // Dark apricot

	ColorBold = "\033[1m"
	ColorDim  = "\033[2m"

	// Background colors with white text - darker backgrounds
	BgTeal     = "\033[38;5;231m\033[48;5;30m"  // White text on dark teal
	BgCoral    = "\033[38;5;231m\033[48;5;167m" // White text on dark coral
	BgAmber    = "\033[38;5;231m\033[48;5;172m" // White text on dark amber
	BgLavender = "\033[38;5;231m\033[48;5;98m"  // White text on dark lavender
	BgMint     = "\033[38;5;231m\033[48;5;71m"  // White text on dark mint
	BgRose     = "\033[38;5;231m\033[48;5;132m" // White text on dark rose
	BgSlate    = "\033[38;5;231m\033[48;5;60m"  // White text on dark slate
)

// GetMethodColor returns custom color code based on HTTP method
func GetMethodColor(method string) string {
	switch method {
	case "GET":
		return BgTeal
	case "POST":
		return BgMint
	case "PUT":
		return BgAmber
	case "DELETE":
		return BgCoral
	case "PATCH":
		return BgLavender
	case "HEAD":
		return BgSlate
	case "OPTIONS":
		return BgRose
	default:
		return ColorReset
	}
}

// GetStatusColor returns custom color code based on HTTP status
func GetStatusColor(status int) string {
	switch {
	case status >= 200 && status < 300:
		return BgMint
	case status >= 300 && status < 400:
		return BgSlate
	case status >= 400 && status < 500:
		return BgAmber
	default:
		return BgCoral
	}
}
