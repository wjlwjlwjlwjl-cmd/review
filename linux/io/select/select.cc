#include <bits/types/struct_timeval.h>
#include <cstdio>
#include <cstdlib>
#include <unistd.h>
#include <sys/select.h>

// 检测标准输入，并将内容读取出来
// select 的缺点
// 核心是 fd_set 的大小是固定的 
// 1. 传参麻烦
// 2. 从用户态拷贝到内核态开销大
// 3. 内核态需要遍历这个结构，获取所有要监听的文件描述符
// 4. 大小固定，查看 sizeof(fd_set)

int main(){
    fd_set fs;
    FD_ZERO(&fs);
    FD_SET(0, &fs);

    while(1){
        struct timeval timeval; // 当 timeval 中两个时间都为0，不阻塞立即返回
        timeval.tv_sec = 0;
        timeval.tv_usec = 0;
        int ret = select(2, &fs, nullptr, nullptr, &timeval);
        if(ret == -1){
            perror("select fail");
            exit(1);
        }
        if(FD_ISSET(0, &fs)){ // select 判断是否一个文件描述符是否就位，看 fd_set 中相应标志位是否置位
            char buf[1024] = {0};
            ret = read(0, buf, sizeof(buf) - 1);
            printf("stdin ready: %s\n", buf);
            fflush(stdout);
        }
        else{
            printf("stdin not ready\n");
            fflush(stdout);
        }
        FD_ZERO(&fs);
        FD_SET(0, &fs);
        sleep(2);
    }
    return 0;
}