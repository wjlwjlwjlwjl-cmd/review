#include <cstdio>
#include <signal.h>
#include <unistd.h>
#include <csignal>

void handler(int signal){
    printf("signal received: %d\n", signal);
}

int main(){
    sigset_t set, oset;
    sigemptyset(&set);
    sigemptyset(&oset);

    sigaddset(&set, SIGINT); // 给二号信号添加信号屏蔽字
    sigprocmask(SIG_BLOCK, &set, nullptr); // 还有 SIG_UNBLOCK，取消阻塞；SIG_SETMASK，直接覆盖原来的信号屏蔽字

    printf("======打印递达的信号: %d=======\n", getpid());
    while(1){
        sleep(1);
        sigset_t pending;
        sigpending(&pending);
        for(int i = 31; i >= 1; i--){
            if(sigismember(&pending, i)){
                printf("%d ", 1);
            }
            else{
                printf("%d ", 0);
            }
        }
        printf("\n");
    }

    return 0;
}
