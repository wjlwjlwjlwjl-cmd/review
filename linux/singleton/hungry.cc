// 懒汉模式

#include <iostream>
#include <thread>
#include <vector>

class Singleton{
private:
    inline static int data = 1;
public:
    int* GetInstance(){
        return &data;
    }
};

int main(){
    std::vector<std::thread> threads;
    threads.resize(10);
    Singleton singleton;
    for(auto& thread: threads){
        thread = std::thread([&](){
            std::cout << singleton.GetInstance() << std::endl;
        });
    }
    for(auto& thread: threads){
        if(thread.joinable()){
            thread.detach();
        }
    }
    return 0;
}
