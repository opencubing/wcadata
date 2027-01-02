package chart

type HeatCell struct {
	Text, Detail string
	Tone         int
}

const NoTone = -1 // for a cell without a value

type HeatHeading struct{ Name, Icon string }
