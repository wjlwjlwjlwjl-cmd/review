#include <cstdio>
#include <cstdlib>
#include <sys/shm.h>
#include <unistd.h>

int main(){
    key_t key = ftok(".", 0x666);
    int shmid = shmget(key, 26, SHM_RDONLY);
    if(shmid == -1){
        perror("get shared memory fail");
        exit(1);
    }
    char* addr = (char*)shmat(shmid, nullptr, 0);
    for(int i = 0; i < 26; i++){
        printf("read from shared memory: %s\n", addr);
        sleep(1);
    }
    if(-1 == shmdt(addr)){
        perror("shared memory detach fail");
        exit(1);
    }

    return 0;
}
