package csv

import (
	"errors"
	"strings"
	"testing"

	"github.com/giraffesyo/downmark"
)

func TestConvertDelimiter(t *testing.T) {
	e := downmark.New(downmark.WithoutBuiltins())
	Register(e)
	for _, tt := range []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "ragged semicolon",
			input: "name;score\nalice;1\nbob\ncarol;3\n",
			want:  "| name | score |\n| --- | --- |\n| alice | 1 |\n| bob |  |\n| carol | 3 |\n",
		},
		{
			name:  "ragged tab with quoted fields",
			input: "name\tscore\n\"Alice, A.\nA.\"\t1\nBob\n\"Carol, C.\"\t3\n",
			want:  "| name | score |\n| --- | --- |\n| Alice, A. A. | 1 |\n| Bob |  |\n| Carol, C. | 3 |\n",
		},
		{
			name:  "ragged pipe with a long record",
			input: "name|score\nAlice|1\nBob\nCarol|3|extra\nDan|4\n",
			want:  "| name | score |\n| --- | --- |\n| Alice | 1 |\n| Bob |  |\n| Carol | 3 |\n| Dan | 4 |\n",
		},
		{
			name:  "ragged candidates favor more matching records",
			input: "name, group;score\nAlice, A.;1\nBob, B.\nCarol;3\nDan;4\n",
			want:  "| name, group | score |\n| --- | --- |\n| Alice, A. | 1 |\n| Bob, B. |  |\n| Carol | 3 |\n| Dan | 4 |\n",
		},
		{
			name:  "consistent delimiter beats ragged candidate",
			input: "name;label,score\nAlice; A.,1\nBob,2\nCarol; C.,3\n",
			want:  "| name;label | score |\n| --- | --- |\n| Alice; A. | 1 |\n| Bob | 2 |\n| Carol; C. | 3 |\n",
		},
		{
			name:  "comma wins consistent tie",
			input: "name,label;score\nAlice,A.;1\nBob,B.;2\n",
			want:  "| name | label;score |\n| --- | --- |\n| Alice | A.;1 |\n| Bob | B.;2 |\n",
		},
		{
			name:  "one column with occasional semicolons",
			input: "name; label\nAlice\nBob; B.\nCarol\n",
			want:  "| name; label |\n| --- |\n| Alice |\n| Bob; B. |\n| Carol |\n",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, err := e.Convert(t.Context(), strings.NewReader(tt.input), downmark.StreamInfo{Extension: ".csv"})
			if err != nil {
				t.Fatal(err)
			}
			if res.Markdown != tt.want {
				t.Errorf("Markdown = %q, want %q", res.Markdown, tt.want)
			}
		})
	}
}

func TestResultLimitStopsTableRendering(t *testing.T) {
	e := downmark.New(downmark.WithoutBuiltins())
	Register(e)
	input := "a,b,c,d,e,f,g,h\n1,2,3,4,5,6,7,8\n"
	res, err := e.Convert(
		downmark.WithResultLimit(t.Context(), 32),
		strings.NewReader(input),
		downmark.StreamInfo{Extension: ".csv"},
	)
	if !errors.Is(err, downmark.ErrResultTooLarge) {
		t.Fatalf("err = %v (res=%v), want ErrResultTooLarge", err, res)
	}
}
