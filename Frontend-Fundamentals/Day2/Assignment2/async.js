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

async function fetchUser(id) {
    try {
        const user = await getUserData(id);
        console.log("Success:", user);
    } catch (error) {
        console.log("Failure:", error);
    }
}

fetchUser(1); 
fetchUser(0); 