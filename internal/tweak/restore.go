package tweak

import (
	"encoding/base64"
	"unicode/utf16"
)

// RestoreScript makes a restore point with the PowerShell of Windows (5.1).
// Windows makes at most one restore point a day for a program and skips
// the rest without an error, so the limit is lifted while it runs and put
// back afterwards.
const RestoreScript = `$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [Text.Encoding]::UTF8
$key = 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\SystemRestore'
$name = 'SystemRestorePointCreationFrequency'
$old = (Get-ItemProperty -Path $key -Name $name -ErrorAction SilentlyContinue).$name
New-ItemProperty -Path $key -Name $name -Value 0 -PropertyType DWord -Force | Out-Null
try {
  Checkpoint-Computer -Description 'tweak4win' -RestorePointType MODIFY_SETTINGS
} finally {
  if ($null -eq $old) { Remove-ItemProperty -Path $key -Name $name -ErrorAction SilentlyContinue }
  else { Set-ItemProperty -Path $key -Name $name -Value $old }
}
`

// Encode makes the argument of -EncodedCommand: the script in UTF-16LE,
// in base64.
func Encode(script string) string {
	u := utf16.Encode([]rune(script))
	b := make([]byte, 2*len(u))
	for i, c := range u {
		b[2*i] = byte(c)
		b[2*i+1] = byte(c >> 8)
	}
	return base64.StdEncoding.EncodeToString(b)
}
