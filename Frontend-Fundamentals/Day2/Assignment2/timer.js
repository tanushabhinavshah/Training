function startCountdown(seconds) {
    let timeLeft = seconds;

    console.log(`Timer started for ${timeLeft} seconds...`);

    const intervalId = setInterval(() => {
        timeLeft--;

        if (timeLeft > 0) {
            console.log(`Time left: ${timeLeft} seconds`);
        } else {
            console.log("Time's up!");
            clearInterval(intervalId);
        }
    }, 1000);
}

startCountdown(10);