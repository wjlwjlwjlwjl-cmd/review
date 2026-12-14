#include <cstdlib>
#include <fcntl.h>
#include <sys/syscall.h>
#include <unistd.h>
#include <cstdio>
#include <cstring>

int main(){
    // 从标准输入读取，写到管道；从管道读取，写到屏幕
    char buf[1024];
    int fd[2];

    // 分配的读写文件描述符是当前可用的最小的两个（一般分配到 3 4）
    // 两个文件描述符，其 file_struct 中指向相同的虚拟 inode，写入、读取的地方是内核缓冲区（Linux 下一般是 64 kb），而不是真的落到磁盘上的文件
    if(pipe(fd)){
        perror("create pipe fail");
        exit(1);
    }
    printf("fd[0]: %d, fd[1]: %d", fd[0], fd[1]);

    while(fgets(buf, sizeof(buf), stdin)){
        int len = strlen(buf);
        if(write(fd[1], buf, len) != len){
            perror("write to pipe");
            exit(1);
        }
        memset(buf, 0, len);
        if(read(fd[0], buf, len) != len){
            perror("read from pipe");
        }
        fputs(buf, stdout);
    }

    // 可以放一个 guard 来实现 close
    return 0;
}
