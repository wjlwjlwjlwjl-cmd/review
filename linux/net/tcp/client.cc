#include <csignal>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <string>
#include <sys/socket.h>
#include <netinet/in.h>
#include <arpa/inet.h>
#include <unistd.h>

class client{
public:
    void Init(){
        sockfd_ = socket(AF_INET, SOCK_STREAM, 0);
        if(sockfd_ < 0){
            perror("socket error");
            exit(1);
        }
    }

    void SendMessage(const char* message){
        struct sockaddr_in addr;
        addr.sin_family = AF_INET;
        addr.sin_port = htons(server_port_);
        addr.sin_addr.s_addr = inet_addr("127.0.0.1");
        
        int len = sizeof(addr);
        if(connect(sockfd_, (struct sockaddr*)&addr, len) < 0){
            perror("connect error");
            exit(1);
        }
        printf("Client connect to server %s:%d\n", inet_ntoa(addr.sin_addr), ntohs(addr.sin_port));

        if(write(sockfd_, message, strlen(message)) < 0){
            perror("write error");
            exit(1);
        }
        printf("Client send message %s\n", message);

        char buf[1024];
        len = read(sockfd_, buf, sizeof(buf) - 1);
        if(len < 0){
            perror("read error");
            exit(1);
        }
        buf[len] = '\0';
        printf("Client receive message %s\n", buf);
    }

    ~client(){
        close(sockfd_);
    }
private:
    int sockfd_ = 0;
    int server_port_ = 8080;
};

int main(){
    client client;
    client.Init();
    client.SendMessage("Hello, server!");
    return 0;
}