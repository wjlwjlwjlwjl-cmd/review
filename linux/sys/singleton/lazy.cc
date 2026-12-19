// 饿汉模式
// 需要保证线程安全

#include <atomic>
#include <mutex>
#include <thread>
#include <vector>
#include <iostream>

class Singleton{
private:
    std::atomic<int*> data_ = nullptr;
    inline static std::mutex mtx_;
public:
    int* GetInstance(){
        int* p = data_.load(std::memory_order_acquire);
        if(p == nullptr){
            std::lock_guard<std::mutex> lock(mtx_);
            p = data_.load(std::memory_order_relaxed);
            if(p == nullptr){
                p = new int(10);
                data_.store(p, std::memory_order_release);
            }
        }
        return p;
    }
};

int main(){
    std::vector<std::thread> threads;
    threads.resize(10);
    Singleton singleton;
    for(auto& thread: threads){
        thread = std::thread([&](){
            std::cout << singleton.GetInstance() << " value: " << *(singleton.GetInstance()) << std::endl;
        });
    }
    for(auto& thread: threads){
        if(thread.joinable()){
            thread.join();
        }
    }
    return 0;
}
