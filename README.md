# xmppClient
xmpp "client" in Go using Mellium library (work in progress)  

## How to run code
Currently, there is no UI, so whatever you write in client.go main method will be executed.  
Steps:  
- Write your user details in config/client.json file  
- Uncomment some code you want to try out   
- compile: go build  
- run: ./xmppClient


## Implemented Features:
- handling received stanza (handlers.go)
- connecting/disconnecting to a server (setup.go)
- utilities for printing(in various formats:) (utils.go)
- iq stanza (iq.go)
  - get Roster
  - get Disco Info
  - get Disco Items
  - ping
- message stanza (message.go)
  - send message
  - send location via message(mac only) (location.go)
- presence stanza (presence.go)
  - send online/offline presence
  
## How I get location 
When you run the code, you will be asked to give permissions (hopefully) to access your location. Check in settings to make sure the app(s) has permission  

xmpplocation directory contains 2 .app files that are used to get current location from a Mac computer using objective-C  
CLocationApp.app - uses C to call objC  
XmppLocation.app - uses Python to call objC  (has virtual environment)

Note: Code for C is taken from https://github.com/narqo/playground-go/tree/master/osx-core-location and bundled into .app  
Note: I do not use any of the .go code, because it doesn't ask for permission (it has to be a .app)

## How to make .app on Mac (general steps)
1. Create directory with app name eg. CLocation.app  
2. Create directory Contents inside
3. Create file Info.plist: "a property list file that every macOS (and iOS) app bundle uses to store metadata about the app. macOS uses it to know how to run the app, what its name is, and what permissions it requires."
4. Create directories MacOS and Resources inside CLocation  
5. Compile code and put in MacOS directory  
I did: clang -framework Foundation -framework CoreLocation -ObjC main.m location_manager_darwin.m -o GetLocationApp
6. Make sure it has execute permission: chmod +x ~/Desktop/CLocationApp.app/Contents/MacOS/GetLocationApp  
I used this for the python app. You will notice the .py file is in Resources and I used shell script inside MacOS dir to call it
7. In both apps I use Resources dir to log output, in this case location json, and then I read that file.  
8. Sign the app. When you do this, _CodeSignature directory will be created  
I did: codesign --force --deep --sign - ~/Desktop/CLocation.app
9. Click on the app to run it :D  
or do from terminal: open CLocation.app