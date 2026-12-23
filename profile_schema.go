package main
import("encoding/json";"fmt";"os";"path/filepath")
const profileSchema=1
// Schema 0 is the existing flat v4.5 Config. Schema 1 retains every field and
// adds a version. Preserve the exact old bytes before the first replacement.
func writeVersionedProfile(path string,c Config)error{
 if !validOptions(c.Options){return fmt.Errorf("Invalid saved generation settings")};if c.Schema>profileSchema{return fmt.Errorf("Unsupported generation profile schema")};c.Schema=profileSchema
 if old,e:=os.ReadFile(path);e==nil{var prior Config;if json.Unmarshal(old,&prior)!=nil||prior.Schema>profileSchema{return fmt.Errorf("Unsupported or corrupt generation profile schema")};if e=atomicWrite(filepath.Join(filepath.Dir(path),"backups",filepath.Base(path)+"-"+digest(old)+".json"),old);e!=nil{return e}}else if !os.IsNotExist(e){return e}
 raw,e:=json.Marshal(c);if e!=nil{return e};return atomicWrite(path,raw)
}
