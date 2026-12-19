// UDP 服务器

#include <csignal>
#include <cstdio>
#include <cstdlib>
#include <unistd.h>
#include <sys/socket.h>
#include <netinet/in.h>
#include <arpa/inet.h>
#include <cstring>

int sockfd = 0;

void handle(int signo){
    close(signo);
    printf("Server exit\n");
    exit(0);
}

class Server{
public:
    void Init(){
        signal(SIGINT, handle);

        sockfd = socket(AF_INET, SOCK_DGRAM, 0);
        if(sockfd < 0){
            perror("socket error");
            exit(1);
        }

        struct sockaddr_in addr;
        addr.sin_family = AF_INET;
        addr.sin_port = htons(port_);
        addr.sin_addr.s_addr = INADDR_ANY;

        int len = sizeof(addr);
        if(bind(sockfd, (struct sockaddr*)&addr, len) < 0){
            perror("bind error");
            exit(1);
        }
        printf("Server bind to port %d\n, press Ctrl+C to exit\n", port_);
    }

    void Start(){
        while(flag_){
            char buffer[1024];
            struct sockaddr_in client_addr;
            socklen_t addr_len = sizeof(client_addr);
            ssize_t recv_len = recvfrom(sockfd, buffer, sizeof(buffer) - 1, 0,
                                        (struct sockaddr*)&client_addr, &addr_len);
            if(recv_len < 0){
                perror("recvfrom error");
                continue;
            }
            buffer[recv_len] = '\0';
            printf("Received from %s:%d: %s\n", inet_ntoa(client_addr.sin_addr),
                   ntohs(client_addr.sin_port), buffer);

            const char* response = "Message received";
            sendto(sockfd, response, strlen(response), 0,
                   (struct sockaddr*)&client_addr, addr_len);
        }
    }
private:
    int port_ = 8080;
    bool flag_ = true;
};

int main(){
    Server server;
    server.Init();
    server.Start();
    return 0;
}