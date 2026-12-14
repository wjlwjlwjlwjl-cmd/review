#include <ostream>
#include <sys/shm.h>
#include <cstdio>
#include <cstdlib>
#include <sys/ipc.h>
#include <unistd.h>

int main(){
    key_t key = ftok(".", 0x666);
    int shmid = shmget(key, 26, IPC_CREAT | IPC_EXCL | 0666);
    if(shmid == -1){
        perror("create shared memory fail");
        exit(1);
    }

    char* addr = (char*)shmat(shmid, nullptr, 0);

    for(int i = 0; i < 26; i++){
        addr[i] = 'a' + i;
        printf("server write: %c\n", 'a' + i);
        sleep(1);
    }
    sleep(5);
    printf("server exit, shared memory released\n");
    if(shmdt(addr) == -1){
        perror("shared memory detach fail");
        exit(1);
    }
    if(shmctl(shmid, IPC_RMID, nullptr) == -1){
        perror("shared memory delete fail");
        exit(1);
    }
    return 0;
}
