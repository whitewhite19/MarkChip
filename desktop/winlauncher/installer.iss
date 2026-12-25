#ifndef AppVersion
  #define AppVersion "2.0.0"
#endif

[Setup]
AppId={{8D6D6C7C-3F42-4B7A-9C35-96144C9A2001}
AppName=MarkChip
AppVersion={#AppVersion}
AppVerName=MarkChip {#AppVersion}
AppPublisher=MarkChip Contributors
AppPublisherURL=https://github.com/whitewhite19/MarkChip
AppSupportURL=https://github.com/whitewhite19/MarkChip/issues
DefaultDirName={autopf}\MarkChip
DefaultGroupName=MarkChip
AllowNoIcons=yes
LicenseFile=..\..\LICENSE
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
OutputDir=dist
OutputBaseFilename=MarkChip-v{#AppVersion}-win64-Setup
SetupIconFile=..\icon.ico
UninstallDisplayIcon={app}\MarkChip.exe
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"

[Files]
Source: "dist\MarkChip.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\README.md"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\MarkChip"; Filename: "{app}\MarkChip.exe"
Name: "{group}\{cm:UninstallProgram,MarkChip}"; Filename: "{uninstallexe}"
Name: "{autodesktop}\MarkChip"; Filename: "{app}\MarkChip.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\MarkChip.exe"; Description: "{cm:LaunchProgram,MarkChip}"; Flags: nowait postinstall skipifsilent
