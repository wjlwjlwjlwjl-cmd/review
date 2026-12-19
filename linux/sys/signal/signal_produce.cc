#include <csignal>
#include <unistd.h>
#include <signal.h>
#include <stdio.h>

typedef void(*signal_t)(int);

void handle(int signo){
    printf("%d received\n", signo);
}

int main(){
    signal(SIGINT, handle); // 自定义处理 SIGINT
    alarm(10);
    int i = 1;
    while(1){
        i++;
        printf("%d\n", i);
    }
    return 0;
}
