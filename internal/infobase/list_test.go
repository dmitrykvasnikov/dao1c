package infobase

import (
	"reflect"
	"strings"
	"testing"
)

func TestRegistrations(t *testing.T) {
	data := `[Группа]
ID=group
[Файл]
Connect=File="/example/мой; ""тест""";
Folder=/Группа/
Version=8.5
[Сервер]
ID=example
Connect=Srvr="srv.example";Ref="demo";Other=";File=ignored";
[Другая]
Connect=ws=unknown;
`
	want := []Entry{{Name: "Файл", File: `/example/мой; "тест"`, Folder: "/Группа/", Version: "8.5"}, {Name: "Сервер", ID: "example", Server: "srv.example", Ref: "demo"}, {Name: "Другая"}}
	for _, s := range []string{data, "\ufeff" + strings.ReplaceAll(data, "\n", "\r\n")} {
		got, err := parse(strings.NewReader(s))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%#v %v", got, err)
		}
	}
}
func TestInvalid(t *testing.T) {
	for _, s := range []string{"[bad", "\xff", "[a]\nConnect=File=\"private", "[a]\nConnect=File=private;\nConnect=Ref=b"} {
		_, err := parse(strings.NewReader(s))
		if err == nil || strings.Contains(err.Error(), "private") {
			t.Fatal(err)
		}
	}
}
