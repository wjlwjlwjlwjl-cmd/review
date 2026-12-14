#include <cstdlib>
#include <sys/types.h>
#include <sys/stat.h>
#include <unistd.h>
#include <fcntl.h>
#include <cstdio>

int main(){
    int fout = open("fifo_read.cc.bak", O_CREAT | O_RDWR | O_APPEND, 0644);
    if(fout == -1) {
        perror("create bak fail");
        exit(1);
    }
    int fin = open("fifo", O_RDONLY);
    if(fin == -1){
        perror("open fifo for read fail");
        exit(1);
    }
    char buf[1024];
    int n;
    while((n = read(fin, buf, 1024)) > 0){
        write(fout, buf, n);
    }
    close(fin);
    close(fout);
    unlink("fifo");
    return 0;
}
