function getUserData(userId) {
    return new Promise((resolve, reject) => {
        if (userId === 1) {
            resolve({
                name: "Akshay",
                age: 25,
                city: "Pune"
            });
        } else if (userId === 0) {
            reject("Error: User not found!");
        } else {
            reject("Error: Invalid User ID");
        }
    });
}

// success if id = 1
getUserData(1)
    .then((user) => {
        console.log("Success:", user);
    })
    .catch((error) => {
        console.error(error);
    });

// failure if id = 0
getUserData(0)
    .then((user) => {
        console.log("Success:", user);
    })
    .catch((error) => {
        console.error("Failure:", error);
    });