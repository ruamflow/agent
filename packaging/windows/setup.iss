; Built by packaging/windows/build.ps1. Installs for the current user only.
#define App "RuamFlow Agent"
#define Exe "ruamflow-agent.exe"
[Setup]
AppId={{6E0F3C57-9A0B-4B0E-8B1B-3C1E1B8E6A11}
AppName={#App}
AppVersion={#Version}
AppPublisher=RuamFlow
AppPublisherURL=https://github.com/ruamflow/agent
DefaultDirName={localappdata}\Programs\{#App}
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0.19045
DisableProgramGroupPage=yes
DisableDirPage=yes
DisableReadyPage=yes
CloseApplications=no
OutputDir=..\..\dist
OutputBaseFilename=ruamflow-agent-setup-{#Version}
SetupIconFile=..\..\assets\icon.ico
UninstallDisplayIcon={app}\{#Exe}
WizardStyle=modern
ShowLanguageDialog=no

[Languages]
Name: "th"; MessagesFile: "compiler:Languages\Thai.isl"
Name: "en"; MessagesFile: "compiler:Default.isl"

[CustomMessages]
th.Finish=ติดตั้งเสร็จแล้ว%n%nไอคอนอยู่ข้างนาฬิกา ถ้าไม่เห็น ให้กดลูกศร ^ แล้วลากไอคอนลงมาวางข้างนาฬิกา
en.Finish=Installed.%n%nThe icon is next to the clock. If you cannot see it, choose the ^ arrow and drag the icon next to the clock.
th.RemoveData=ลบค่าที่ตั้งไว้และเว็บที่จับคู่ด้วยไหม
en.RemoveData=Also remove the settings and paired sites?
th.StillRunning=ปิดโปรแกรมที่เปิดอยู่ไม่ได้ กรุณาปิดจากไอคอนข้างนาฬิกาแล้วลองใหม่
en.StillRunning=The running agent could not be closed. Quit it from its icon next to the clock and try again.

[Files]
Source: "..\..\dist\{#Exe}"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\LICENSE"; DestDir: "{app}"; DestName: "LICENSE.txt"; Flags: ignoreversion
Source: "..\..\dist\THIRD_PARTY_LICENCES.txt"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{userprograms}\{#App}"; Filename: "{app}\{#Exe}"

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueName: "{#App}"; ValueType: none; Flags: uninsdeletevalue dontcreatekey

[Run]
Filename: "{app}\{#Exe}"; Flags: nowait

[Code]
function QuitAgent(): Boolean;
var Code: Integer;
begin
  Result := True;
  if FileExists(ExpandConstant('{app}\{#Exe}')) then
    Result := Exec(ExpandConstant('{app}\{#Exe}'), 'quit', '', SW_HIDE, ewWaitUntilTerminated, Code) and (Code = 0);
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  if not QuitAgent() then Result := CustomMessage('StillRunning');
end;

procedure CurPageChanged(CurPageID: Integer);
begin
  if CurPageID = wpFinished then WizardForm.FinishedLabel.Caption := CustomMessage('Finish');
end;

function InitializeUninstall(): Boolean;
begin
  Result := QuitAgent();
  if not Result then SuppressibleMsgBox(CustomMessage('StillRunning'), mbError, MB_OK, IDOK);
end;

procedure CurUninstallStepChanged(Step: TUninstallStep);
begin
  if Step = usPostUninstall then
    if SuppressibleMsgBox(CustomMessage('RemoveData'), mbConfirmation, MB_YESNO or MB_DEFBUTTON2, IDNO) = IDYES then
      DelTree(ExpandConstant('{localappdata}\{#App}'), True, True, True);
end;
