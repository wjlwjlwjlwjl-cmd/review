#include <csignal>
#include <cstdio>
#include <cstdlib>
#include <string>
#include <sys/socket.h>
#include <netinet/in.h>
#include <arpa/inet.h>
#include <unistd.h>

int sockfd = 0;

void handle(int signo){
    close(sockfd);
    printf("Server exit\n");
    exit(0);
}

class Server{
public:
    void Init(){
        signal(SIGINT, handle);
        
        sockfd = socket(AF_INET, SOCK_STREAM, 0);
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
        printf("Server bind to port %d, press Ctrl+C to exit\n", port_);

        int opt = 0;
        setsockopt(sockfd, SOL_SOCKET, SO_REUSEADDR, &opt, sizeof(opt));
        if(listen(sockfd, 0) < 0){
            perror("listen error");
            exit(1);
        }
        printf("Server listen on port %d\n", port_);
    }

    void Start(){
        while(1){
            sockaddr_in addr;
            socklen_t len = sizeof(addr);
            
            int conn_id = accept(sockfd, (struct sockaddr*)&addr, &len);
            if(conn_id < 0){
                perror("accept error");
                continue;
            }

            char buf[1024];
            len = read(conn_id, buf, sizeof(buf) - 1);
            if(len == 0){
                // 消息读完了
                close(conn_id);
                continue;
            }
            if(len < 0){
                perror("read error");
                close(conn_id);
                continue;
            }
            buf[len] = '\0';
            printf("Server read %d bytes from %s:%d\n", len, inet_ntoa(addr.sin_addr), ntohs(addr.sin_port));

            std::string resp = "Hello from server";

            if((resp.size() != write(conn_id, resp.c_str(), resp.size()))){
                perror("write error");
                close(conn_id);
                continue;
            }

            close(conn_id);
        }
    }
private:
    int port_ = 8080;
};

int main(){
    Server server;
    server.Init();
    server.Start();
    return 0;
}