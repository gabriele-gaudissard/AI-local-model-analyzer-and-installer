package main
import("os")
// Keep one previous runtime until a subsequent successful repair. No model or
// user-data path is part of this replacement.
func promoteRuntime(stage,destination string)error{
 previous:=destination+".previous"
 if _,e:=os.Stat(destination);e==nil{if e=os.RemoveAll(previous);e!=nil{return e};if e=os.Rename(destination,previous);e!=nil{return e}}else if !os.IsNotExist(e){return e}
 if e:=os.Rename(stage,destination);e!=nil{_ = os.Rename(previous,destination);return e};return nil
}
