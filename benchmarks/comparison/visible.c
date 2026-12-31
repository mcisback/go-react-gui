// Waits until the content of the application is on the screen, not only its window: all of them have a magenta background.
// It prints how many milliseconds have passed since the time in the argument, in nanoseconds.
#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <stdio.h>
#include <stdlib.h>
#include <time.h>
#include <unistd.h>

static long long now(void) {
	struct timespec t;
	clock_gettime(CLOCK_REALTIME, &t);
	return t.tv_sec * 1000000000LL + t.tv_nsec;
}

int main(int argc, char **argv) {
	Display *d = XOpenDisplay(NULL);
	if (argc < 2 || !d) return 2;
	long long start = atoll(argv[1]);
	while (now() - start < 30000000000LL) {
		XImage *i = XGetImage(d, DefaultRootWindow(d), 300, 250, 1, 1, AllPlanes, ZPixmap);
		unsigned long p = XGetPixel(i, 0, 0);
		XDestroyImage(i);
		if ((p >> 16 & 255) > 200 && (p >> 8 & 255) < 60 && (p & 255) > 200) {
			printf("%.0f\n", (now() - start) / 1e6);
			return 0;
		}
		usleep(2000);
	}
	return 1;
}
