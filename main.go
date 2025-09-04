package main

import (
    "bufio"
    "encoding/json"
    "fmt"
    "os"
    "regexp"
    "strings"
    "time"
)

type Event struct {
    Ts      int64             `json:"ts"`
    Host    string            `json:"host"`
    App     string            `json:"app"`
    Level   string            `json:"level"`
    Msg     string            `json:"msg"`
    Fields  map[string]string `json:"fields"`
    Authors string            `json:"authors"`
}

var kv = regexp.MustCompile(`([A-Za-z0-9_]+)=([^\s]+)`) // key=value

func parseLine(line string) *Event {
    e := &Event{Ts: time.Now().Unix(), Host: "", App: "", Level: "info", Msg: line, Fields: map[string]string{}, Authors: "t.me/Bengamin_Button t.me/XillenAdapter"}
    parts := strings.Fields(line)
    if len(parts) > 0 {
        e.App = parts[0]
    }
    for _, m := range kv.FindAllStringSubmatch(line, -1) {
        if len(m) == 3 {
            k := strings.ToLower(m[1])
            v := m[2]
            switch k {
            case "host":
                e.Host = v
            case "level":
                e.Level = v
            default:
                e.Fields[k] = v
            }
        }
    }
    return e
}

func main() {
    fmt.Println("t.me/Bengamin_Button t.me/XillenAdapter")
    in := bufio.NewScanner(os.Stdin)
    enc := json.NewEncoder(os.Stdout)
    for in.Scan() {
        e := parseLine(in.Text())
        _ = enc.Encode(e)
    }
}

package main
import (
    "fmt"
)
func main(){
    fmt.Println("t.me/Bengamin_Button t.me/XillenAdapter")
}
