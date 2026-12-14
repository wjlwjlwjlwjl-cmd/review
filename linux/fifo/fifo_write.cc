#include <cstdlib>
#include <sys/types.h>
#include <sys/stat.h>
#include <unistd.h>
#include <fcntl.h>
#include <cstdio>

int main(){
    int fin = open("fifo_read.cc", O_RDONLY);
    if(fin == -1) {
        perror("open fail");
        exit(1);
    }
    if(mkfifo("fifo", 0644) == -1){
        perror("create fifo fail");
        exit(1);
    }

    int fout = open("fifo", O_WRONLY);
    if(fout == -1){
        perror("open fifo for write fail");
        exit(1);
    }

    char buf[1024];
    int n;
    while((n = read(fin, buf, 1024)) > 0){
        write(fout, buf, n);
    }
    close(fin);
    close(fout);
    return 0;
}
