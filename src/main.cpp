#include <iostream>
#include <BetterSerialPlotter/BSP.hpp>
#ifdef WIN32
    #include <Windows.h>
#endif

using namespace bsp;

// this makes it so that there is no window

#include <iostream>
#include <csignal>
#include <cstdlib>
#include <unistd.h>
#include <execinfo.h>

// Async-signal-safe write for logs
void safe_print(const char* str) {
    size_t len = 0;
    while (str[len]) len++;
    [[maybe_unused]] ssize_t written = write(STDERR_FILENO, str, len);
}

void crash_handler(int signum) {
    // 1. Alert the logs safely
    safe_print("\n--- CRASH INTERCEPTED ---\n");
    safe_print("Signal received: ");
    
    char sig_buf[10];
    snprintf(sig_buf, sizeof(sig_buf), "%d\n", signum);
    safe_print(sig_buf);

    // 2. Generate and print a backtrace
    void* array[30];
    int size = backtrace(array, 30);
    
    safe_print("Stack trace:\n");
    backtrace_symbols_fd(array, size, STDERR_FILENO); // Async-signal-safe

    // 3. Exit or re-raise signal to generate an actual core dump
    safe_print("-------------------------\n");
    _exit(EXIT_FAILURE); // Bypasses atexit cleanup to prevent loops
}


#ifdef WIN32
int WINAPI wWinMain(HINSTANCE hInstance, HINSTANCE hPrevInstance, PWSTR pCmdLine, int nCmdShow)
#else
int main()
#endif

{

    // Signals to catch
    const int handled_signals[] = {
        SIGSEGV, // Segmentation fault (invalid memory access)
        SIGFPE,  // Erroneous arithmetic operation (divide by zero)
        SIGILL,  // Illegal instruction
        SIGBUS,  // Bus error (bad memory access alignment)
        SIGABRT  // Sent by abort() function
    };

    for (int sig : handled_signals) {
        std::signal(sig, crash_handler);
    }

    // Trigger a sample crash to test (Dereferencing a null pointer)
    volatile int* p = nullptr;
    *p = 42; 

    BSP bsp_app;
    bsp_app.run();
    return 0;
}


