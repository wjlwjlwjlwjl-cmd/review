#include <cstdio>
#include <cstdlib>
#include <poll.h>
#include <sys/poll.h>
#include <unistd.h>

// 监听标准输入
// poll 主要是在参数上作出的优化
// 相对 select，poll 的优点：
// 1. 参数更加方便，按需传入 struct pollfd 数组即可
// 2. 没有监听上限
// 缺点：
// 1. struct pollfd 数组从用户态拷贝到内核态开销
// 2. 用户态获取具体结果需要再遍历一遍 struct pollfd 数组，但可能只有一两个就绪

int main(){
    struct pollfd fds;
    fds.fd = 0;
    fds.events = POLLIN;
    while(1){
        sleep(1); // 每 1 秒检测一次
        int ret = poll(&fds, 1, 0);
        if(ret == -1){
            perror("poll fail");
            exit(1);
        }
        else if(ret == 0){
            printf("poll timeout\n");
        }
        else{
            if(fds.revents == POLLIN){
                char buf[1024] = {0};
                read(1, buf, sizeof(buf) - 1);
                printf("stdin ready: %s\n", buf);
            }
        }
    }
    return 0;
}