package main
import (
  "encoding/json"; "fmt"; "os"
)
type Rule struct { Name string `json:"name"`; Value float64 `json:"value"`; Threshold float64 `json:"threshold"` }
func main(){ if len(os.Args)<2 { fmt.Println("usage: configurable-alerting-engine rules.json"); return }; var rules []Rule; f,_:=os.ReadFile(os.Args[1]); json.Unmarshal(f,&rules); for _,r:= range rules { state:="OK"; if r.Value > r.Threshold { state="ALERT" }; fmt.Printf("[%s] %s value=%.2f threshold=%.2f\n", state, r.Name, r.Value, r.Threshold) } }
