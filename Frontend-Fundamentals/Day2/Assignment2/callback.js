function delayedExecution(callback) {
    console.log("Timer for 10s started");
    
    setTimeout(callback, 10000); // 10s delay
}

function myCallback() {
    console.log("Callback executed successfully after 10 seconds!");
}

// Passing the function as an argument
delayedExecution(myCallback);