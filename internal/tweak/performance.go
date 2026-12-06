package tweak

// Keys that several tweaks use.
const (
	keyDesktop    = `Control Panel\Desktop`
	keyAdvanced   = `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`
	keyPersonal   = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`
	keyMultimedia = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Multimedia\SystemProfile`
	keyFileSystem = `SYSTEM\CurrentControlSet\Control\FileSystem`
	keyContent    = `Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager`
	keyEdge       = `SOFTWARE\Policies\Microsoft\Edge`
)

// performance is the Performance tab.
var performance = []*Tweak{
	// Visual effects
	{
		ID: "transparency", Category: "Visual effects", Level: Recommended, Effect: Now, Notify: true,
		Title:  "Turn off transparency effects",
		About:  "The taskbar, Start and the title bars are no longer see-through. The graphics card does less work for each window that moves, which helps most on computers without a graphics card of their own.",
		Values: []Value{{Root: HKCU, Key: keyPersonal, Name: "EnableTransparency", On: DW(0), Off: DW(1)}},
	},
	{
		ID: "min-animate", Category: "Visual effects", Level: Recommended, Effect: SignOut,
		Title:  "Turn off the animation of windows that are minimized and maximized",
		About:  "A window goes to the taskbar and comes back at once, without the zoom animation.",
		Values: []Value{{Root: HKCU, Key: keyDesktop + `\WindowMetrics`, Name: "MinAnimate", On: SZ("0"), Off: SZ("1")}},
	},
	{
		ID: "taskbar-animations", Category: "Visual effects", Level: Recommended, Effect: SignOut,
		Title:  "Turn off taskbar animations",
		About:  "The buttons on the taskbar appear and change without animation.",
		Values: []Value{{Root: HKCU, Key: keyAdvanced, Name: "TaskbarAnimations", On: DW(0), Off: DW(1)}},
	},
	{
		ID: "aero-peek", Category: "Visual effects", Level: Recommended, Effect: SignOut,
		Title:  "Turn off Peek at the desktop",
		About:  "Pointing at the far end of the taskbar no longer makes all windows transparent to show the desktop. A click there still shows the desktop.",
		Values: []Value{{Root: HKCU, Key: `Software\Microsoft\Windows\DWM`, Name: "EnableAeroPeek", On: DW(0), Off: DW(1)}},
	},
	{
		ID: "menu-delay", Category: "Visual effects", Level: Recommended, Effect: SignOut,
		Title:  "Open submenus faster",
		About:  "A submenu opens after 100 ms instead of 400 ms when the mouse points at it.",
		Values: []Value{{Root: HKCU, Key: keyDesktop, Name: "MenuShowDelay", On: SZ("100"), Off: SZ("400")}},
	},

	// Start and Explorer
	{
		ID: "startup-delay", Category: "Start and Explorer", Level: Recommended, Effect: SignOut,
		Title:  "Start the apps of the startup list without delay",
		About:  "Windows waits about ten seconds after sign-in before it starts the apps that start with Windows, so that the desktop appears first. Without the wait they are ready sooner. On a slow disk the desktop may take a moment longer.",
		Values: []Value{{Root: HKCU, Key: `Software\Microsoft\Windows\CurrentVersion\Explorer\Serialize`, Name: "StartupDelayInMSec", On: DW(0), Off: Absent}},
	},
	{
		ID: "folder-type", Category: "Start and Explorer", Level: Recommended, Effect: SignOut,
		Title:  "Do not guess the type of each folder",
		About:  "Explorer looks at the files of a folder to choose between the views for documents, pictures, music and videos. In a large folder, such as Downloads, that makes it slow to open. With this, every folder gets the general view, which you can still change per folder.",
		Values: []Value{{Root: HKCU, Key: `Software\Classes\Local Settings\Software\Microsoft\Windows\Shell\Bags\AllFolders\Shell`, Name: "FolderType", On: SZ("NotSpecified"), Off: Absent}},
	},

	// Apps in the background
	{
		ID: "background-apps", Category: "Apps in the background", Level: Limited, Effect: SignOut,
		Title:  "Do not let Store apps run in the background",
		About:  "Apps from the Store, such as Mail, Phone Link and Weather, no longer run when they are closed. They use less memory and battery, but they cannot show notifications or update their tile when they are not open. Programs that are not from the Store are not affected.",
		Values: []Value{{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\AppPrivacy`, Name: "LetAppsRunInBackground", On: DW(2), Off: Absent}},
	},
	{
		ID: "widgets", Category: "Apps in the background", Level: Recommended, Effect: SignOut,
		Title: "Turn off Widgets (News and interests)",
		About: "The Widgets board and its button on the taskbar are gone, and so is the browser engine that keeps it up to date in the background.",
		Values: []Value{
			{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Dsh`, Name: "AllowNewsAndInterests", On: DW(0), Off: Absent},
			{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\Windows Feeds`, Name: "EnableFeeds", On: DW(0), Off: Absent},
		},
	},
	{
		ID: "edge-background", Category: "Apps in the background", Level: Recommended, Effect: Restart,
		Title: "Do not keep Edge running when it is closed",
		About: "Edge starts with Windows (Startup boost) and keeps running after its last window is closed, so that it opens faster. Without that, it uses no memory when you do not use it.",
		Values: []Value{
			{Root: HKLM, Key: keyEdge, Name: "StartupBoostEnabled", On: DW(0), Off: Absent},
			{Root: HKLM, Key: keyEdge, Name: "BackgroundModeEnabled", On: DW(0), Off: Absent},
		},
	},

	// Games
	{
		ID: "game-dvr", Category: "Games", Level: Recommended, Effect: SignOut,
		Title: "Turn off background recording of games",
		About: "Game DVR records the last minutes of a game all the time, in case you want to save them. That costs frame rate. Screenshots with the Game Bar keep working.",
		Values: []Value{
			{Root: HKCU, Key: `System\GameConfigStore`, Name: "GameDVR_Enabled", On: DW(0), Off: DW(1)},
			{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\GameDVR`, Name: "AllowGameDVR", On: DW(0), Off: Absent},
		},
	},
	{
		ID: "gpu-scheduling", Category: "Games", Level: Limited, Effect: Restart, MinBuild: 19041,
		Title:  "Turn on hardware-accelerated GPU scheduling",
		About:  "The graphics card schedules its own work, which can lower latency in games. It needs a recent graphics card and driver; with an older driver it has no effect, and with a few it causes stutter. Windows 11 turns it on by itself for many graphics cards.",
		Values: []Value{{Root: HKLM, Key: `SYSTEM\CurrentControlSet\Control\GraphicsDrivers`, Name: "HwSchMode", On: DW(2), Off: Absent}},
	},
	{
		ID: "system-responsiveness", Category: "Games", Level: Limited, Effect: Restart,
		Title:  "Give games and audio more processor time",
		About:  "Windows keeps 20% of the processor for background work while multimedia plays. This lowers that to 10%. The effect is small on most computers, and background work such as a download goes slower during a game.",
		Values: []Value{{Root: HKLM, Key: keyMultimedia, Name: "SystemResponsiveness", On: DW(10), Off: DW(20)}},
	},
	{
		ID: "network-throttling", Category: "Games", Level: Limited, Effect: Restart,
		Title:  "Do not slow down the network while multimedia plays",
		About:  "Windows limits network traffic that is not multimedia while audio or video plays, to keep playback smooth on slow computers. Without the limit, downloads and online games are not held back. On an old computer audio may crackle during a large download.",
		Values: []Value{{Root: HKLM, Key: keyMultimedia, Name: "NetworkThrottlingIndex", On: DW(0xffffffff), Off: DW(10)}},
	},
	{
		ID: "mouse-acceleration", Category: "Games", Level: NotRecommended, Effect: SignOut,
		Title: "Turn off mouse acceleration (Enhance pointer precision)",
		About: "The pointer moves as far as the mouse does, however fast it moves. Many players aim better that way, but on a large screen the pointer needs more movement of the mouse. A matter of taste, not of speed.",
		Values: []Value{
			{Root: HKCU, Key: `Control Panel\Mouse`, Name: "MouseSpeed", On: SZ("0"), Off: SZ("1")},
			{Root: HKCU, Key: `Control Panel\Mouse`, Name: "MouseThreshold1", On: SZ("0"), Off: SZ("6")},
			{Root: HKCU, Key: `Control Panel\Mouse`, Name: "MouseThreshold2", On: SZ("0"), Off: SZ("10")},
		},
	},

	// Power
	{
		ID: "power-plan", Category: "Power", Level: Limited, Effect: Now, Special: PowerPlan,
		Title: "Use the High performance power plan",
		About: "The processor stays at a high speed instead of slowing down when there is little to do. Programs respond a bit faster, but the computer uses more power, gets warmer and a laptop runs out of battery sooner. Computers with Modern Standby do not have this plan.",
	},
	{
		ID: "power-throttling", Category: "Power", Level: Limited, Effect: Restart,
		Title:  "Turn off power throttling",
		About:  "Windows runs programs in the background on the slow, efficient cores of the processor and at a lower speed. Without that, background work is done faster, and a laptop runs out of battery sooner.",
		Values: []Value{{Root: HKLM, Key: `SYSTEM\CurrentControlSet\Control\Power\PowerThrottling`, Name: "PowerThrottlingOff", On: DW(1), Off: Absent}},
	},
	{
		ID: "hibernation", Category: "Power", Level: Limited, Effect: Now, Special: Hibernation,
		Title: "Turn off hibernation",
		About: "Deletes hiberfil.sys, which takes as much disk space as a large part of the memory. Without it, the computer cannot hibernate and Fast Startup is off, so a cold start takes a bit longer. Sleep keeps working.",
	},

	// Services
	{
		ID: "sysmain", Category: "Services", Level: Limited, Effect: Now,
		Title:   "Turn off SysMain (Superfetch)",
		About:   "SysMain loads the programs you use often into memory before you start them. On a computer with an SSD that gains little and the disk activity it causes is wasted. On a hard disk, keep it.",
		Service: &Service{Name: "SysMain", Start: 2},
	},
	{
		ID: "search-indexing", Category: "Services", Level: Limited, Effect: Now,
		Title:   "Turn off search indexing",
		About:   "The Windows Search service reads your files to make an index, which uses the disk and the processor after you change many files. Without it, Start still finds apps and settings, but searching for files in Start, Explorer and Outlook gets slow.",
		Service: &Service{Name: "WSearch", Start: 2, Delayed: true},
	},
	{
		ID: "maps-broker", Category: "Services", Level: Recommended, Effect: Now,
		Title:   "Turn off the Downloaded Maps Manager",
		About:   "A service that keeps offline maps for the Maps app up to date. Maps keeps working online.",
		Service: &Service{Name: "MapsBroker", Start: 2, Delayed: true},
	},
	{
		ID: "print-spooler", Category: "Services", Level: NotRecommended, Effect: Now,
		Title:   "Turn off the Print Spooler",
		About:   "Only if this computer never prints: printing, also to PDF, stops working. It was the way in for several attacks, so it is also safer.",
		Service: &Service{Name: "Spooler", Start: 2},
	},

	// Disk
	{
		ID: "last-access", Category: "Disk", Level: Recommended, Effect: Restart, MinBuild: 17134,
		Title:  "Do not record when files were last opened",
		About:  "NTFS writes the time a file was last opened each time it is read, which is a write for every read. Few programs use it. Windows already skips it on large disks; this skips it on all of them.",
		Values: []Value{{Root: HKLM, Key: keyFileSystem, Name: "NtfsDisableLastAccessUpdate", On: DW(0x80000001), Off: DW(0x80000002)}},
	},
	{
		ID: "short-names", Category: "Disk", Level: Limited, Effect: Restart,
		Title:  "Do not make 8.3 short names for new files",
		About:  "NTFS gives every file a second, short name (PROGRA~1) for programs from the time of MS-DOS. Without it, creating files in large folders is faster. Very old programs and installers may need those names.",
		Values: []Value{{Root: HKLM, Key: keyFileSystem, Name: "NtfsDisable8dot3NameCreation", On: DW(1), Off: DW(2)}},
	},
	{
		ID: "maintenance", Category: "Disk", Level: NotRecommended, Effect: Now,
		Title:  "Turn off Automatic Maintenance",
		About:  "Windows does its maintenance when the computer is not used: it optimizes the disks (TRIM on an SSD), checks the disk and installs updates. Turning that off avoids the disk activity, but an SSD gets slower over time without TRIM.",
		Values: []Value{{Root: HKLM, Key: `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Schedule\Maintenance`, Name: "MaintenanceDisabled", On: DW(1), Off: Absent}},
	},

	// Network
	{
		ID: "delivery-optimization", Category: "Network", Level: Recommended, Effect: Restart,
		Title:  "Do not share updates with other computers",
		About:  "Delivery Optimization uploads parts of Windows updates to other computers, on your network and on the internet. Without it, updates come from Microsoft only, and your upload bandwidth is your own.",
		Values: []Value{{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\DeliveryOptimization`, Name: "DODownloadMode", On: DW(0), Off: Absent}},
	},

	// Shutdown
	{
		ID: "service-timeout", Category: "Shutdown", Level: Limited, Effect: Restart,
		Title:  "Wait 2 seconds instead of 5 for services at shutdown",
		About:  "At shutdown, Windows waits for each service that does not stop. A shorter wait makes shutdown faster when a service hangs; a service that needed the time may lose what it was writing.",
		Values: []Value{{Root: HKLM, Key: `SYSTEM\CurrentControlSet\Control`, Name: "WaitToKillServiceTimeout", On: SZ("2000"), Off: SZ("5000")}},
	},
	{
		ID: "auto-end-tasks", Category: "Shutdown", Level: NotRecommended, Effect: SignOut,
		Title:  "Close apps that do not respond at shutdown without asking",
		About:  "Windows no longer shows which apps keep it from shutting down. Work in those apps that was not saved is lost.",
		Values: []Value{{Root: HKCU, Key: keyDesktop, Name: "AutoEndTasks", On: SZ("1"), Off: Absent}},
	},
}
