package tweak

const (
	keyDataCollection = `SOFTWARE\Policies\Microsoft\Windows\DataCollection`
	keyConsent        = `SOFTWARE\Microsoft\Windows\CurrentVersion\CapabilityAccessManager\ConsentStore`
)

// privacy is the Privacy tab.
var privacy = []*Tweak{
	// Diagnostic data
	{
		ID: "telemetry", Category: "Diagnostic data", Level: Recommended, Effect: Restart,
		Title:  "Send as little diagnostic data as possible",
		About:  "Windows sends only the required diagnostic data, not the optional data about the apps you use and the websites you visit. Windows Enterprise and Education send nothing at all with this setting.",
		Values: []Value{{Root: HKLM, Key: keyDataCollection, Name: "AllowTelemetry", On: DW(0), Off: Absent}},
	},
	{
		ID: "diagtrack", Category: "Diagnostic data", Level: Recommended, Effect: Now,
		Title:   "Turn off the Connected User Experiences and Telemetry service",
		About:   "The service that collects the diagnostic data and sends it. Without it nothing is collected in the background, which also saves some disk and processor time.",
		Service: &Service{Name: "DiagTrack", Start: 2},
	},
	{
		ID: "feedback", Category: "Diagnostic data", Level: Recommended, Effect: SignOut,
		Title:  "Never ask for feedback",
		About:  "Windows no longer shows questions about how you like it. The Feedback Hub still works when you open it.",
		Values: []Value{{Root: HKLM, Key: keyDataCollection, Name: "DoNotShowFeedbackNotifications", On: DW(1), Off: Absent}},
	},
	{
		ID: "tailored", Category: "Diagnostic data", Level: Recommended, Effect: SignOut,
		Title:  "No tips and ads based on diagnostic data",
		About:  "Microsoft does not use your diagnostic data to choose the tips, ads and recommendations it shows you.",
		Values: []Value{{Root: HKCU, Key: `Software\Policies\Microsoft\Windows\CloudContent`, Name: "DisableTailoredExperiencesWithDiagnosticData", On: DW(1), Off: Absent}},
	},
	{
		ID: "ceip", Category: "Diagnostic data", Level: Recommended, Effect: Restart,
		Title:  "Turn off the Customer Experience Improvement Program",
		About:  "The older program that sends how Windows is used, which some parts of Windows still use.",
		Values: []Value{{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\SQMClient\Windows`, Name: "CEIPEnable", On: DW(0), Off: Absent}},
	},
	{
		ID: "error-reporting", Category: "Diagnostic data", Level: Limited, Effect: Now,
		Title:  "Do not send error reports to Microsoft",
		About:  "When a program crashes, Windows no longer sends a report about it, which may contain parts of the memory of that program. Microsoft and the makers of the program then do not learn about the crash, and Windows cannot suggest a fix.",
		Values: []Value{{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\Windows Error Reporting`, Name: "Disabled", On: DW(1), Off: Absent}},
	},
	{
		ID: "typing-data", Category: "Diagnostic data", Level: Recommended, Effect: SignOut,
		Title:  "Do not send what you type and write to Microsoft",
		About:  "Windows no longer sends samples of what you type and write with a pen, which it uses to improve the suggestions of the touch keyboard and handwriting recognition.",
		Values: []Value{{Root: HKCU, Key: `Software\Microsoft\Input\TIPC`, Name: "Enabled", On: DW(0), Off: DW(1)}},
	},

	// Ads and suggestions
	{
		ID: "advertising-id", Category: "Ads and suggestions", Level: Recommended, Effect: SignOut,
		Title:  "Turn off the advertising ID",
		About:  "Apps can no longer use one ID to follow you across apps for ads. You still see ads, but not based on what you did in other apps.",
		Values: []Value{{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\AdvertisingInfo`, Name: "DisabledByGroupPolicy", On: DW(1), Off: Absent}},
	},
	{
		ID: "suggested-apps", Category: "Ads and suggestions", Level: Recommended, Effect: SignOut,
		Title: "Do not install suggested apps by themselves",
		About: "Windows no longer installs games and apps that Microsoft promotes, such as Candy Crush, and does not pin them in Start.",
		Values: []Value{
			{Root: HKCU, Key: keyContent, Name: "SilentInstalledAppsEnabled", On: DW(0), Off: DW(1)},
			{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\CloudContent`, Name: "DisableWindowsConsumerFeatures", On: DW(1), Off: Absent},
		},
	},
	{
		ID: "start-suggestions", Category: "Ads and suggestions", Level: Recommended, Effect: SignOut,
		Title: "No suggestions and promoted apps in Start",
		About: "Start shows no suggested apps and no recommendations for tips, shortcuts and new apps. The files you used recently stay.",
		Values: []Value{
			{Root: HKCU, Key: keyContent, Name: "SystemPaneSuggestionsEnabled", On: DW(0), Off: DW(1)},
			{Root: HKCU, Key: keyContent, Name: "SubscribedContent-338388Enabled", On: DW(0), Off: DW(1)},
			{Root: HKCU, Key: keyAdvanced, Name: "Start_IrisRecommendations", On: DW(0), Off: Absent},
		},
	},
	{
		ID: "tips", Category: "Ads and suggestions", Level: Recommended, Effect: SignOut,
		Title: "No tips and tricks while you use Windows",
		About: "Windows no longer shows notifications with tips, tricks and suggestions about how to use it.",
		Values: []Value{
			{Root: HKCU, Key: keyContent, Name: "SubscribedContent-338389Enabled", On: DW(0), Off: DW(1)},
			{Root: HKCU, Key: keyContent, Name: "SoftLandingEnabled", On: DW(0), Off: DW(1)},
		},
	},
	{
		ID: "lock-screen-tips", Category: "Ads and suggestions", Level: Recommended, Effect: SignOut,
		Title: "No fun facts, tips and ads on the lock screen",
		About: "The lock screen shows its picture without texts from Microsoft.",
		Values: []Value{
			{Root: HKCU, Key: keyContent, Name: "RotatingLockScreenOverlayEnabled", On: DW(0), Off: DW(1)},
			{Root: HKCU, Key: keyContent, Name: "SubscribedContent-338387Enabled", On: DW(0), Off: DW(1)},
		},
	},
	{
		ID: "settings-suggestions", Category: "Ads and suggestions", Level: Recommended, Effect: SignOut,
		Title: "No suggested content in Settings",
		About: "Settings no longer shows suggestions, such as for Microsoft 365 or OneDrive, next to the settings.",
		Values: []Value{
			{Root: HKCU, Key: keyContent, Name: "SubscribedContent-338393Enabled", On: DW(0), Off: DW(1)},
			{Root: HKCU, Key: keyContent, Name: "SubscribedContent-353694Enabled", On: DW(0), Off: DW(1)},
			{Root: HKCU, Key: keyContent, Name: "SubscribedContent-353696Enabled", On: DW(0), Off: DW(1)},
		},
	},
	{
		ID: "finish-setup", Category: "Ads and suggestions", Level: Recommended, Effect: SignOut,
		Title:  "Do not ask to finish setting up the device",
		About:  "Windows no longer shows the full screen after an update that asks you to sign in with a Microsoft account, back up to OneDrive or try Microsoft 365.",
		Values: []Value{{Root: HKCU, Key: `Software\Microsoft\Windows\CurrentVersion\UserProfileEngagement`, Name: "ScoobeSystemSettingEnabled", On: DW(0), Off: Absent}},
	},

	// Search and activity
	{
		ID: "web-search", Category: "Search and activity", Level: Recommended, Effect: SignOut,
		Title: "Do not search the web from Start",
		About: "What you type in Start is no longer sent to Bing, and Start no longer shows web results. It finds apps, settings and files faster.",
		Values: []Value{
			{Root: HKCU, Key: `Software\Policies\Microsoft\Windows\Explorer`, Name: "DisableSearchBoxSuggestions", On: DW(1), Off: Absent},
			{Root: HKCU, Key: `Software\Microsoft\Windows\CurrentVersion\Search`, Name: "BingSearchEnabled", On: DW(0), Off: Absent},
		},
	},
	{
		ID: "cloud-search", Category: "Search and activity", Level: Recommended, Effect: SignOut,
		Title:  "Do not search OneDrive and Outlook from Start",
		About:  "Start searches only this computer, not your files and mail in the cloud of Microsoft.",
		Values: []Value{{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\Windows Search`, Name: "AllowCloudSearch", On: DW(0), Off: Absent}},
	},
	{
		ID: "activity-history", Category: "Search and activity", Level: Recommended, Effect: SignOut,
		Title: "Do not keep an activity history",
		About: "Windows no longer records which apps, files and websites you used, and does not send that record to Microsoft.",
		Values: []Value{
			{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\System`, Name: "PublishUserActivities", On: DW(0), Off: Absent},
			{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\System`, Name: "UploadUserActivities", On: DW(0), Off: Absent},
		},
	},
	{
		ID: "clipboard-sync", Category: "Search and activity", Level: Recommended, Effect: SignOut,
		Title:  "Do not sync the clipboard across devices",
		About:  "What you copy is not sent to your other devices through the cloud of Microsoft. The clipboard history on this computer keeps working.",
		Values: []Value{{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\System`, Name: "AllowCrossDeviceClipboard", On: DW(0), Off: Absent}},
	},
	{
		ID: "settings-sync", Category: "Search and activity", Level: Limited, Effect: SignOut,
		Title: "Do not sync settings with a Microsoft account",
		About: "Your theme, passwords, language and other settings are no longer stored with your Microsoft account. You set up each computer by hand.",
		Values: []Value{
			{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\SettingSync`, Name: "DisableSettingSync", On: DW(2), Off: Absent},
			{Root: HKLM, Key: `SOFTWARE\Policies\Microsoft\Windows\SettingSync`, Name: "DisableSettingSyncUserOverride", On: DW(1), Off: Absent},
		},
	},

	// AI
	{
		ID: "recall", Category: "Copilot and AI", Level: Recommended, Effect: SignOut, MinBuild: 26100,
		Title:  "Turn off Recall",
		About:  "Recall takes a screenshot of the screen every few seconds and makes it searchable. With this it takes none.",
		Values: []Value{{Root: HKCU, Key: `Software\Policies\Microsoft\Windows\WindowsAI`, Name: "DisableAIDataAnalysis", On: DW(1), Off: Absent}},
	},
	{
		ID: "copilot", Category: "Copilot and AI", Level: Recommended, Effect: SignOut, MinBuild: 22000,
		Title:  "Turn off Copilot in Windows",
		About:  "Removes Copilot from the taskbar and the side of the screen. The newer Copilot app is an app of its own; clean4win removes it.",
		Values: []Value{{Root: HKCU, Key: `Software\Policies\Microsoft\Windows\WindowsCopilot`, Name: "TurnOffWindowsCopilot", On: DW(1), Off: Absent}},
	},
	{
		ID: "edge-copilot", Category: "Copilot and AI", Level: Recommended, Effect: Restart,
		Title:  "Turn off the sidebar and Copilot in Edge",
		About:  "Edge no longer shows the sidebar with Copilot, which can read the page you are looking at.",
		Values: []Value{{Root: HKLM, Key: keyEdge, Name: "HubsSidebarEnabled", On: DW(0), Off: Absent}},
	},

	// Edge
	{
		ID: "edge-personalization", Category: "Edge", Level: Recommended, Effect: Restart,
		Title: "Edge: do not use browsing for ads and recommendations",
		About: "Edge no longer sends the websites you visit to Microsoft to personalize ads, news and other content, and shows no shopping and other recommendations.",
		Values: []Value{
			{Root: HKLM, Key: keyEdge, Name: "PersonalizationReportingEnabled", On: DW(0), Off: Absent},
			{Root: HKLM, Key: keyEdge, Name: "ShowRecommendationsEnabled", On: DW(0), Off: Absent},
			{Root: HKLM, Key: keyEdge, Name: "EdgeShoppingAssistantEnabled", On: DW(0), Off: Absent},
		},
	},
	{
		ID: "edge-diagnostic", Category: "Edge", Level: Recommended, Effect: Restart,
		Title:  "Edge: send only the required diagnostic data",
		About:  "Edge no longer sends optional data about how you use the browser and the websites you visit.",
		Values: []Value{{Root: HKLM, Key: keyEdge, Name: "DiagnosticData", On: DW(0), Off: Absent}},
	},

	// App permissions
	{
		ID: "location", Category: "App permissions", Level: Limited, Effect: Now,
		Title:  "Turn off location for this computer",
		About:  "No app and no part of Windows can find out where the computer is. Maps, weather for your location, Find my device and setting the time zone by location stop working.",
		Values: []Value{{Root: HKLM, Key: keyConsent + `\location`, Name: "Value", On: SZ("Deny"), Off: SZ("Allow")}},
	},
	{
		ID: "account-info", Category: "App permissions", Level: Limited, Effect: Now,
		Title:  "Do not let apps read your name, picture and account",
		About:  "Apps can no longer read the name, picture and e-mail address of your account. Some apps then ask for them or show a generic name.",
		Values: []Value{{Root: HKLM, Key: keyConsent + `\userAccountInformation`, Name: "Value", On: SZ("Deny"), Off: SZ("Allow")}},
	},
}
