package tweak

// theme is the Theme tab. Its tweaks are a matter of taste, so they have
// no level; the presets combine them.
var theme = []*Tweak{
	// Colours
	{
		ID: "dark-apps", Category: "Colours", Level: Neutral, Effect: Now, Notify: true,
		Title:  "Dark mode for apps",
		About:  "Apps that follow Windows, such as Settings, Explorer and the 4win apps, are dark.",
		Values: []Value{{Root: HKCU, Key: keyPersonal, Name: "AppsUseLightTheme", On: DW(0), Off: DW(1)}},
	},
	{
		ID: "dark-windows", Category: "Colours", Level: Neutral, Effect: Now, Notify: true,
		Title:  "Dark mode for Windows",
		About:  "The taskbar, Start, the notifications and the menus of Windows are dark.",
		Values: []Value{{Root: HKCU, Key: keyPersonal, Name: "SystemUsesLightTheme", On: DW(0), Off: DW(1)}},
	},
	{
		ID: "accent-taskbar", Category: "Colours", Level: Neutral, Effect: Now, Notify: true,
		Title:  "Accent colour on Start and the taskbar",
		About:  "Start and the taskbar get the accent colour instead of black. Windows only shows it with dark mode for Windows.",
		Values: []Value{{Root: HKCU, Key: keyPersonal, Name: "ColorPrevalence", On: DW(1), Off: DW(0)}},
	},
	{
		ID: "accent-titlebars", Category: "Colours", Level: Neutral, Effect: Now, Notify: true,
		Title:  "Accent colour on title bars and window borders",
		About:  "The title bar of the active window gets the accent colour, as in Windows 8 and 10.",
		Values: []Value{{Root: HKCU, Key: `Software\Microsoft\Windows\DWM`, Name: "ColorPrevalence", On: DW(1), Off: DW(0)}},
	},

	// Taskbar and Start
	{
		ID: "taskbar-left", Category: "Taskbar and Start", Level: Neutral, Effect: SignOut, MinBuild: 22000,
		Title:  "Start button and apps on the left of the taskbar",
		About:  "The taskbar of Windows 11 puts the Start button and the apps in the middle. This puts them on the left, where they were in Windows 10.",
		Values: []Value{{Root: HKCU, Key: keyAdvanced, Name: "TaskbarAl", On: DW(0), Off: Absent}},
	},
	{
		ID: "taskview-button", Category: "Taskbar and Start", Level: Neutral, Effect: SignOut,
		Title:  "Hide the Task View button",
		About:  "The button for Task View and virtual desktops is gone from the taskbar. Win+Tab still opens Task View.",
		Values: []Value{{Root: HKCU, Key: keyAdvanced, Name: "ShowTaskViewButton", On: DW(0), Off: DW(1)}},
	},

	// Explorer
	{
		ID: "classic-menu", Category: "Explorer", Level: Neutral, Effect: SignOut, MinBuild: 22000,
		Title:  "Full right-click menu, without \"Show more options\"",
		About:  "A right-click in Explorer and on the desktop shows the full menu of Windows 10 at once, with the items that programs add to it.",
		Values: []Value{{Root: HKCU, Key: `Software\Classes\CLSID\{86ca1aa0-34aa-4e8b-a509-50c905bae2a2}\InprocServer32`, Name: "", On: SZ(""), Off: Absent, RemoveKeys: 2}},
	},
	{
		ID: "compact-view", Category: "Explorer", Level: Neutral, Effect: SignOut, MinBuild: 22000,
		Title:  "Compact view in Explorer",
		About:  "Less space between the files in Explorer, so more of them fit, as in Windows 10.",
		Values: []Value{{Root: HKCU, Key: keyAdvanced, Name: "UseCompactMode", On: DW(1), Off: DW(0)}},
	},
	{
		ID: "file-extensions", Category: "Explorer", Level: Neutral, Effect: SignOut,
		Title:  "Show file name extensions",
		About:  "Explorer shows report.pdf instead of report. That also makes it harder to be fooled by a program that is called invoice.pdf.exe.",
		Values: []Value{{Root: HKCU, Key: keyAdvanced, Name: "HideFileExt", On: DW(0), Off: DW(1)}},
	},
	{
		ID: "hidden-files", Category: "Explorer", Level: Neutral, Effect: SignOut,
		Title:  "Show hidden files and folders",
		About:  "Explorer shows the files and folders that are marked hidden, such as AppData, a bit dimmed.",
		Values: []Value{{Root: HKCU, Key: keyAdvanced, Name: "Hidden", On: DW(1), Off: DW(2)}},
	},
	{
		ID: "open-this-pc", Category: "Explorer", Level: Neutral, Effect: SignOut,
		Title:  "Open Explorer at This PC",
		About:  "Explorer opens at This PC, with the disks, instead of at Home with recent files.",
		Values: []Value{{Root: HKCU, Key: keyAdvanced, Name: "LaunchTo", On: DW(1), Off: Absent}},
	},

	// Desktop
	{
		ID: "this-pc-icon", Category: "Desktop", Level: Neutral, Effect: SignOut,
		Title:  "Show This PC on the desktop",
		About:  "The This PC icon is on the desktop, as on older versions of Windows.",
		Values: []Value{{Root: HKCU, Key: `Software\Microsoft\Windows\CurrentVersion\Explorer\HideDesktopIcons\NewStartPanel`, Name: "{20D04FE0-3AEA-1069-A2D8-08002B30309D}", On: DW(0), Off: Absent}},
	},
	{
		ID: "wallpaper-quality", Category: "Desktop", Level: Neutral, Effect: Now,
		Title:  "Do not lower the quality of the wallpaper",
		About:  "Windows compresses a JPEG wallpaper to 85% quality, which shows in gradients. This keeps it at full quality, from the next time you set a wallpaper.",
		Values: []Value{{Root: HKCU, Key: keyDesktop, Name: "JPEGImportQuality", On: DW(100), Off: Absent}},
	},
}

var themePresets = []Preset{
	{Name: "&Dark", Set: map[string]bool{"dark-apps": true, "dark-windows": true}},
	{Name: "&Light", Set: map[string]bool{"dark-apps": false, "dark-windows": false, "accent-taskbar": false}},
	{Name: "Windows 1&0 style", Set: map[string]bool{
		"taskbar-left": true, "classic-menu": true, "compact-view": true,
		"open-this-pc": true, "this-pc-icon": true, "accent-titlebars": true,
	}},
}
