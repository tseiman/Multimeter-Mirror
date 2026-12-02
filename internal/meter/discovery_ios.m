//go:build ios

#import <Foundation/Foundation.h>
#include <dispatch/dispatch.h>
#include <netdb.h>
#include <string.h>

@interface HMCBonjourSearch : NSObject <NSNetServiceBrowserDelegate, NSNetServiceDelegate>
@property(retain) NSNetServiceBrowser *browser;
@property(retain) NSMutableArray *services;
@property(retain) NSMutableDictionary *results;
- (void)start;
- (void)stop;
@end

@implementation HMCBonjourSearch
- (void)start {
    self.services=[NSMutableArray array];self.results=[NSMutableDictionary dictionary];
    self.browser=[[[NSNetServiceBrowser alloc] init] autorelease];
    self.browser.delegate=self;
    [self.browser searchForServicesOfType:@"_lxi._tcp." inDomain:@"local."];
}
- (void)netServiceBrowser:(NSNetServiceBrowser *)browser didFindService:(NSNetService *)service moreComing:(BOOL)more {
    if ([[service.name uppercaseString] rangeOfString:@"HMC8012"].location==NSNotFound) return;
    [self.services addObject:service];service.delegate=self;[service resolveWithTimeout:2.0];
}
- (void)netServiceDidResolveAddress:(NSNetService *)service {
    NSString *address=nil;
    for (NSData *data in service.addresses) {
        const struct sockaddr *sa=(const struct sockaddr *)data.bytes;
        char host[NI_MAXHOST];
        if (getnameinfo(sa,(socklen_t)data.length,host,sizeof(host),NULL,0,NI_NUMERICHOST)!=0) continue;
        address=[NSString stringWithUTF8String:host];
        if(sa->sa_family==AF_INET) break;
    }
    if(!address) return;
    NSString *host=service.hostName ?: @"";
    if([host hasSuffix:@"."])host=[host substringToIndex:host.length-1];
    self.results[service.name]=@{@"Name":service.name,@"Host":host,@"Address":address};
}
- (void)stop {
    self.browser.delegate=nil;[self.browser stop];
    for(NSNetService *service in self.services){service.delegate=nil;[service stop];}
}
- (void)dealloc{[self stop];[_browser release];[_services release];[_results release];[super dealloc];}
@end

char *hmc_discover(double seconds) {
    if([NSThread isMainThread])return strdup("[]");
    __block char *reply=NULL;
    dispatch_semaphore_t done=dispatch_semaphore_create(0);
    dispatch_async(dispatch_get_main_queue(), ^{
        HMCBonjourSearch *search=[[HMCBonjourSearch alloc] init];[search start];
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW,(int64_t)(seconds*NSEC_PER_SEC)),dispatch_get_main_queue(), ^{
            [search stop];
            NSData *data=[NSJSONSerialization dataWithJSONObject:search.results.allValues options:0 error:NULL];
            NSString *json=data?[[[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding] autorelease]:@"[]";
            reply=strdup([json UTF8String]);
            [search release];dispatch_semaphore_signal(done);
        });
    });
    dispatch_semaphore_wait(done,DISPATCH_TIME_FOREVER);
    dispatch_release(done);
    return reply;
}
