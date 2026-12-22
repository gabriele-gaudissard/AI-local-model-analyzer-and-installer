//go:build windows

package main
func pickPortableDirectory()(string,error){return ps("Add-Type -AssemblyName System.Windows.Forms; $d=New-Object Windows.Forms.FolderBrowserDialog; $d.Description='Portable Mode - USB / SSD'; if($d.ShowDialog() -eq 'OK'){[Console]::Write($d.SelectedPath)}")}
