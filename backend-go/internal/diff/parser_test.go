package diff

import (
	"os"
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		file string
		want Stats
	}{
		{
			name: "basic",
			file: "../../testdata/basic.diff",
			want: Stats{
				Files: []FileStat{
					{Path: "config.ini", Added: 2, Deleted: 1},
				},
				TotalAdded:   2,
				TotalDeleted: 1,
			},
		},
		{
			name: "new file",
			file: "../../testdata/new_file.diff",
			want: Stats{
				Files: []FileStat{
					{Path: "new.go", Added: 2},
				},
				TotalAdded: 2,
			},
		},
		{
			name: "deleted file",
			file: "../../testdata/deleted_file.diff",
			want: Stats{
				Files: []FileStat{
					{Path: "old.go", Deleted: 2},
				},
				TotalDeleted: 2,
			},
		},
		{
			name: "binary",
			file: "../../testdata/binary.diff",
			want: Stats{
				Files: []FileStat{
					{Path: "logo.png", Binary: true},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := os.Open(tt.file)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()

			got, err := Parse(f)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
