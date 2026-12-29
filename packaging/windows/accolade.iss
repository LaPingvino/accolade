; Inno Setup script for Accolade. Built by .github/workflows/release.yml:
;   iscc /DAppVersion=0.2.0 /DSourceDir=<dir with Accolade.exe> packaging\windows\accolade.iss

#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif
#ifndef SourceDir
  #define SourceDir "..\.."
#endif

[Setup]
AppId={{6A3B7F0E-4C1D-4B5E-9A1F-ACC01ADE0001}
AppName=Accolade
AppVersion={#AppVersion}
AppPublisher=Joop Kiefte
AppPublisherURL=https://github.com/LaPingvino/accolade
DefaultDirName={autopf}\Accolade
DefaultGroupName=Accolade
UninstallDisplayIcon={app}\Accolade.exe
OutputDir=..\..\dist
OutputBaseFilename=Accolade-{#AppVersion}-Setup
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
; install for the current user unless the user chooses all users
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
LicenseFile=..\..\LICENSE-MIT

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked
Name: "fountainassoc"; Description: "Open screenplay files with Accolade"; GroupDescription: "File associations:"

[Files]
Source: "{#SourceDir}\Accolade.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\LICENSE-MIT"; DestDir: "{app}"; DestName: "LICENSE-MIT.txt"; Flags: ignoreversion
Source: "..\..\LICENSE-GPL"; DestDir: "{app}"; DestName: "LICENSE-GPL.txt"; Flags: ignoreversion

[Icons]
Name: "{group}\Accolade"; Filename: "{app}\Accolade.exe"
Name: "{group}\{cm:UninstallProgram,Accolade}"; Filename: "{uninstallexe}"
Name: "{autodesktop}\Accolade"; Filename: "{app}\Accolade.exe"; Tasks: desktopicon

[Registry]
Root: HKA; Subkey: "Software\Classes\.fountain\OpenWithProgids"; ValueType: string; ValueName: "Accolade.Fountain"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Fountain"; ValueType: string; ValueName: ""; ValueData: "Fountain screenplay"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Fountain\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Fountain\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
; Open With for the other screenplay formats Open reads, never the default
; (packaging_mime_test.go keeps this list in step with the code)
Root: HKA; Subkey: "Software\Classes\.spmd\OpenWithProgids"; ValueType: string; ValueName: "Accolade.Fountain"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.fdx\OpenWithProgids"; ValueType: string; ValueName: "Accolade.FinalDraft"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.FinalDraft"; ValueType: string; ValueName: ""; ValueData: "Final Draft screenplay"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.FinalDraft\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.FinalDraft\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.fdr\OpenWithProgids"; ValueType: string; ValueName: "Accolade.FinalDraftLegacy"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.FinalDraftLegacy"; ValueType: string; ValueName: ""; ValueData: "Final Draft 5-7 screenplay"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.FinalDraftLegacy\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.FinalDraftLegacy\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.fdt\OpenWithProgids"; ValueType: string; ValueName: "Accolade.FinalDraftLegacy"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.fadein\OpenWithProgids"; ValueType: string; ValueName: "Accolade.FadeIn"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.FadeIn"; ValueType: string; ValueName: ""; ValueData: "Fade In screenplay"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.FadeIn\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.FadeIn\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.celtx\OpenWithProgids"; ValueType: string; ValueName: "Accolade.Celtx"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Celtx"; ValueType: string; ValueName: ""; ValueData: "Celtx screenplay"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Celtx\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Celtx\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.trelby\OpenWithProgids"; ValueType: string; ValueName: "Accolade.Trelby"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Trelby"; ValueType: string; ValueName: ""; ValueData: "Trelby screenplay"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Trelby\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Trelby\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.kitsp\OpenWithProgids"; ValueType: string; ValueName: "Accolade.KITScenarist"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.KITScenarist"; ValueType: string; ValueName: ""; ValueData: "KIT Scenarist screenplay"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.KITScenarist\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.KITScenarist\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.osf\OpenWithProgids"; ValueType: string; ValueName: "Accolade.OSF"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.OSF"; ValueType: string; ValueName: ""; ValueData: "Open Screenplay Format screenplay"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.OSF\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.OSF\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.highland\OpenWithProgids"; ValueType: string; ValueName: "Accolade.Highland"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Highland"; ValueType: string; ValueName: ""; ValueData: "Highland screenplay"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Highland\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Highland\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.accolade\OpenWithProgids"; ValueType: string; ValueName: "Accolade.Script"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Script"; ValueType: string; ValueName: ""; ValueData: "Accolade screenplay"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Script\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Script\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.lex\OpenWithProgids"; ValueType: string; ValueName: "Accolade.Lexington"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Lexington"; ValueType: string; ValueName: ""; ValueData: "Lexington screenplay"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Lexington\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.Lexington\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.textbundle\OpenWithProgids"; ValueType: string; ValueName: "Accolade.TextBundle"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.TextBundle"; ValueType: string; ValueName: ""; ValueData: "TextBundle document"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.TextBundle\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.TextBundle\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.textpack\OpenWithProgids"; ValueType: string; ValueName: "Accolade.TextPack"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.TextPack"; ValueType: string; ValueName: ""; ValueData: "TextPack document"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.TextPack\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.TextPack\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\.opml\OpenWithProgids"; ValueType: string; ValueName: "Accolade.OPML"; ValueData: ""; Flags: uninsdeletevalue; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.OPML"; ValueType: string; ValueName: ""; ValueData: "Outline (OPML)"; Flags: uninsdeletekey; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.OPML\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"; Tasks: fountainassoc
Root: HKA; Subkey: "Software\Classes\Accolade.OPML\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""; Tasks: fountainassoc
; Open With for Lexington's settings and format files (.toml), never the default
Root: HKA; Subkey: "Software\Classes\.toml\OpenWithProgids"; ValueType: string; ValueName: "Accolade.TOML"; ValueData: ""; Flags: uninsdeletevalue
Root: HKA; Subkey: "Software\Classes\Accolade.TOML"; ValueType: string; ValueName: ""; ValueData: "Lexington settings or format"; Flags: uninsdeletekey
Root: HKA; Subkey: "Software\Classes\Accolade.TOML\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""
; Accolade's own links (accolade://join#k=…): "Open in Accolade" joins a shared script
Root: HKA; Subkey: "Software\Classes\accolade"; ValueType: string; ValueName: ""; ValueData: "URL:Accolade shared script"; Flags: uninsdeletekey
Root: HKA; Subkey: "Software\Classes\accolade"; ValueType: string; ValueName: "URL Protocol"; ValueData: ""
Root: HKA; Subkey: "Software\Classes\accolade\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\Accolade.exe,0"
Root: HKA; Subkey: "Software\Classes\accolade\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\Accolade.exe"" ""%1"""

[Run]
Filename: "{app}\Accolade.exe"; Description: "{cm:LaunchProgram,Accolade}"; Flags: nowait postinstall skipifsilent
