import time
import objc
import json
from Foundation import NSObject, NSRunLoop, NSDate
from CoreLocation import CLLocationManager, kCLLocationAccuracyBest

class LocationDelegate(NSObject):
    def init(self):
        self = objc.super(LocationDelegate, self).init()
        self.seen_location = False
        self.result = None #added
        return self

    # Called when a new location is available
    def locationManager_didUpdateLocations_(self, manager, locations):
        loc = locations[-1]
        coord = loc.coordinate()

        self.result = {
            "latitude": coord.latitude,
            "longitude": coord.longitude,
            "accuracy": loc.horizontalAccuracy(),
            # "altitude": loc.altitude(),
            "timestamp": loc.timestamp().timeIntervalSince1970()
        }
        self.seen_location = True

    # Called if something goes wrong
    def locationManager_didFailWithError_(self, manager, error):
        self.result = {
            "error": str(error)
        }
        self.seen_location = True
        # print("Error:", error)

def get_location():
    manager = CLLocationManager.alloc().init()
    delegate = LocationDelegate.alloc().init()
    manager.setDelegate_(delegate)

    # request user permission
    manager.requestWhenInUseAuthorization()
    manager.setDesiredAccuracy_(kCLLocationAccuracyBest)
    manager.startUpdatingLocation()

    # Run the macOS event loop until we get a location
    run_loop = NSRunLoop.currentRunLoop()
    timeout = time.time() + 15

    while not delegate.seen_location and time.time() < timeout:
        run_loop.runUntilDate_(NSDate.dateWithTimeIntervalSinceNow_(0.1))

    manager.stopUpdatingLocation()

    return delegate.result

if __name__ == "__main__":
    result = get_location()
    print(json.dumps(result))

