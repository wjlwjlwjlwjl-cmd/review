#include <cstdio>
#include <sys/epoll.h>

int main(){
    int epfd = epoll_create(1);
    printf("%d\n", epfd);
    return 0;
}