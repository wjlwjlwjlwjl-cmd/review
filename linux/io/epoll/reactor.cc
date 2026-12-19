// reactor_demo.c
#include <arpa/inet.h>
#include <errno.h>
#include <fcntl.h>
#include <netinet/in.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/epoll.h>
#include <sys/socket.h>
#include <unistd.h>

#define MAX_EVENTS 64
#define BUF_SIZE 1024

static int set_nonblocking(int fd) {
    int flags = fcntl(fd, F_GETFL, 0);
    if (flags < 0) return -1;
    return fcntl(fd, F_SETFL, flags | O_NONBLOCK);
}

static void handle_accept(int listen_fd, int epfd) {
    // 循环 accept，直到 EAGAIN，配合 ET 模式
    for (;;) {
        struct sockaddr_in cli;
        socklen_t len = sizeof(cli);
        int conn_fd = accept(listen_fd, (struct sockaddr *)&cli, &len);
        if (conn_fd < 0) {
            if (errno == EAGAIN || errno == EWOULDBLOCK) break;
            perror("accept");
            break;
        }
        set_nonblocking(conn_fd);

        struct epoll_event ev;
        ev.events = EPOLLIN | EPOLLET;
        ev.data.fd = conn_fd;
        if (epoll_ctl(epfd, EPOLL_CTL_ADD, conn_fd, &ev) < 0) {
            perror("epoll_ctl add conn");
            close(conn_fd);
        }
    }
}

static void handle_read(int conn_fd, int epfd) {
    char buf[BUF_SIZE];
    for (;;) {
        ssize_t n = read(conn_fd, buf, sizeof(buf));
        if (n > 0) {
            // 简单 echo：把读到的数据写回去
            ssize_t off = 0;
            while (off < n) {
                ssize_t w = write(conn_fd, buf + off, n - off);
                if (w < 0) {
                    if (errno == EAGAIN || errno == EWOULDBLOCK) break;
                    perror("write");
                    goto close_conn;
                }
                off += w;
            }
        } else if (n == 0) {
            // 对端关闭
            goto close_conn;
        } else {
            if (errno == EAGAIN || errno == EWOULDBLOCK) break;
            perror("read");
            goto close_conn;
        }
    }
    return;

close_conn:
    epoll_ctl(epfd, EPOLL_CTL_DEL, conn_fd, NULL);
    close(conn_fd);
    printf("connection closed: fd=%d\n", conn_fd);
}

int main(int argc, char **argv) {
    int port = (argc > 1) ? atoi(argv[1]) : 8888;

    int listen_fd = socket(AF_INET, SOCK_STREAM, 0);
    if (listen_fd < 0) { perror("socket"); exit(1); }

    int opt = 1;
    setsockopt(listen_fd, SOL_SOCKET, SO_REUSEADDR, &opt, sizeof(opt));
    set_nonblocking(listen_fd);

    struct sockaddr_in addr;
    memset(&addr, 0, sizeof(addr));
    addr.sin_family = AF_INET;
    addr.sin_addr.s_addr = htonl(INADDR_ANY);
    addr.sin_port = htons(port);

    if (bind(listen_fd, (struct sockaddr *)&addr, sizeof(addr)) < 0) {
        perror("bind"); exit(1);
    }
    if (listen(listen_fd, SOMAXCONN) < 0) {
        perror("listen"); exit(1);
    }

    int epfd = epoll_create1(0);
    if (epfd < 0) { perror("epoll_create1"); exit(1); }

    struct epoll_event ev;
    ev.events = EPOLLIN | EPOLLET;
    ev.data.fd = listen_fd;
    epoll_ctl(epfd, EPOLL_CTL_ADD, listen_fd, &ev);

    printf("Reactor listening on port %d\n", port);

    struct epoll_event events[MAX_EVENTS];
    for (;;) {
        int n = epoll_wait(epfd, events, MAX_EVENTS, -1);
        if (n < 0) {
            if (errno == EINTR) continue;
            perror("epoll_wait");
            break;
        }
        for (int i = 0; i < n; i++) {
            int fd = events[i].data.fd;
            if (fd == listen_fd) {
                handle_accept(listen_fd, epfd);
            } else {
                handle_read(fd, epfd);
            }
        }
    }

    close(listen_fd);
    close(epfd);
    return 0;
}