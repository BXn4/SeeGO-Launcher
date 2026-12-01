package utils

import (
	"github.com/schollz/progressbar/v3"
)

type ProgressBar struct {
	bar *progressbar.ProgressBar
}

func CreateProgressBar(max int, desc string) *ProgressBar {
	return &ProgressBar{
		bar: progressbar.NewOptions(max,
			progressbar.OptionSetWidth(15),
			progressbar.OptionShowElapsedTimeOnFinish(),
			progressbar.OptionShowIts(),
			progressbar.OptionShowCount(),
			progressbar.OptionSpinnerType(14),
			progressbar.OptionSetDescription(desc),
		)}
}

func (p *ProgressBar) Add(n int) error {
	return p.bar.Add(n)
}

func (p *ProgressBar) Set(n int) error {
	return p.bar.Set(n)
}

func (p *ProgressBar) GetRender() string {
	return p.bar.String()
}

func (p *ProgressBar) Finish() error {
	return p.bar.Finish()
}

func (p *ProgressBar) Describe(desc string) {
	p.bar.Describe(desc)
}
