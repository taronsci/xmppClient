//added by me - to be able to bundle into .app
#import "location_manager_darwin.h"
#import <Foundation/Foundation.h>

int main(int argc, const char * argv[]) {
    @autoreleasepool {
        // Construct log path inside Resources
        NSString *resourcesPath = [[[NSBundle mainBundle] resourcePath] stringByAppendingPathComponent:@"app.log"];

        Location loc;
        int ret = get_current_location(&loc);

        NSString *jsonString;

        if (ret != 0) {
            jsonString = [NSString stringWithFormat:@"{\"error\": \"%d\"}\n", ret];
        } else {
            jsonString = [NSString stringWithFormat:
                          @"{\"latitude\": %f, \"longitude\": %f, \"altitude\": %f, \"horizontalAccuracy\": %f, \"verticalAccuracy\": %f}\n",
                          loc.coordinate.latitude, loc.coordinate.longitude,
                          loc.altitude, loc.horizontalAccuracy, loc.verticalAccuracy];
        }

        // Write JSON to log file (overwrite existing)
        [jsonString writeToFile:resourcesPath atomically:YES encoding:NSUTF8StringEncoding error:nil];
    }
    return 0;
}
