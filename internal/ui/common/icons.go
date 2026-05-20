package common

type Icon int

const (
	FOLDER Icon = iota
	FILE
	S3_BUCKET
	CHEVRON_DOWN
	CHEVRON_LEFT
	CHEVRON_RIGHT
	CHEVRON_UP
	STAR_ON
	STAR_OFF
)

var Icons = map[Icon]string{
	FOLDER:        "\uf07b",
	FILE:          "\uf15b",
	S3_BUCKET:     "\U000f0e0f",
	CHEVRON_DOWN:  "\U000f0140",
	CHEVRON_LEFT:  "\U000f0141",
	CHEVRON_RIGHT: "\U000f0142",
	CHEVRON_UP:    "\U000f0143",

	STAR_ON:  "󰓎 ",
	STAR_OFF: " ",
}
