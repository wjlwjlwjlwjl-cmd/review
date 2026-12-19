#include <cstdio>
#include <cstdlib>
#include <unistd.h>
#include <sys/socket.h>
#include <netinet/in.h>
#include <arpa/inet.h>
#include <cstring>

class Client{
private:
    int sockfd_;

public:
    Client(){
        sockfd_ = socket(AF_INET, SOCK_DGRAM, 0);
        if(sockfd_ < 0){
            perror("socket error");
            exit(1);
        }
    }
    
    // 发送消息，也是需要绑定端口的，但是不需要固定下来，内核会随机分配一个端口
    void SendMessage(const char* message, const char* server_ip, int server_port){
        struct sockaddr_in server_addr;
        server_addr.sin_family = AF_INET;
        server_addr.sin_port = htons(server_port);
        inet_pton(AF_INET, server_ip, &server_addr.sin_addr);

        ssize_t sent_len = sendto(sockfd_, message, strlen(message), 0,
                                  (struct sockaddr*)&server_addr, sizeof(server_addr));
        if(sent_len < 0){
            perror("sendto error");
            return;
        }

        char buffer[1024];
        struct sockaddr_in from_addr;
        socklen_t addr_len = sizeof(from_addr);
        ssize_t recv_len = recvfrom(sockfd_, buffer, sizeof(buffer) - 1, 0,
                                    (struct sockaddr*)&from_addr, &addr_len);
        if(recv_len < 0){
            perror("recvfrom error");
            return;
        }
        char ip_buf[20];
        inet_ntop(AF_INET, &from_addr.sin_addr, ip_buf, sizeof(ip_buf));
        if(ip_buf == nullptr){
            perror("inet_ntop error");
            return;
        }
        buffer[recv_len] = '\0';
        printf("Received from server %s:%d: %s\n", ip_buf, ntohs(from_addr.sin_port), buffer);
    }
};

int main(){
    Client client;
    const char* server_ip = "127.0.0.1";
    int server_port = 8080;
    const char* message = "Hello, UDP Server!";
    for(int i = 0; i < 5; ++i) {
        client.SendMessage(message, server_ip, server_port);
        sleep(1); // Wait for 1 second before sending the next message
    }
    return 0;
}