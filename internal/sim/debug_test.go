package sim_test
import ("testing"; "openemergence/internal/llm"; "openemergence/internal/sim")
func TestDebugSchool(t *testing.T){
 w := sim.NewWorld(1); w.SetRule("spread_day", 0); w.SetBrain(llm.NewStub(1))
 var doc sim.SaveDoc; caught:=false
 for day:=0; day<300 && !caught; day++ { for range sim.DayTicks { w.Tick(); if w.TickCount()%sim.DayTicks != 60 { continue }; doc = w.Snapshot(); atDoor, mixed := false, false; for _, v := range doc.Villagers { if v.AtSchoolTicks > 0 { atDoor = true }; if v.IsChild && v.SchoolMornings > 0 && v.WriteDays > 3*v.SchoolMornings { mixed = true } }; if atDoor && mixed { caught=true; break } } }
 loaded, _ := sim.LoadSave(doc); loaded.SetBrain(llm.NewStub(1))
 for tick:=0; tick<11545; tick++ { w.Tick(); loaded.Tick() }
}
