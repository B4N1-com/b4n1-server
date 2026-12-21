package com.b4n1.server;

/** A program that fails before it ever listens: the early-exit path. */
public final class FailingMain {
    private FailingMain() {
    }

    public static void main(String[] args) {
        System.err.println("refusing to start");
        System.exit(3);
    }
}
