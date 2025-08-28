package com.example;

import jakarta.enterprise.context.ApplicationScoped;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

@ApplicationScoped
public class UserService {

    public String processUser(String userId) {
        try {
            // Blocking operation - bad for Knative
            Thread.sleep(1000);
            
            CountDownLatch latch = new CountDownLatch(1);
            latch.await(5, TimeUnit.SECONDS);
            
            return "Processed user: " + userId;
        } catch (InterruptedException e) {
            return "Error processing user";
        }
    }

    public synchronized String getUser(String id) {
        return "User: " + id;
    }
}
