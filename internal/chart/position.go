package chart

type Position struct {
	X, Y, MedianX float64
	Callout       Callout
}

type Callout struct {
	X, Y, Width, TextWidth, LeadX, LeadY float64
	Label, Initials                      string
}
