module cry2parse

go 1.23.0

require (
	github.com/PuerkitoBio/goquery v1.10.3
	github.com/schollz/progressbar/v3 v3.18.0
	github.com/spf13/cobra v1.8.1
)

replace github.com/PuerkitoBio/goquery => ./third_party/goquery

replace github.com/schollz/progressbar/v3 => ./third_party/progressbar/v3

replace github.com/spf13/cobra => ./third_party/cobra
