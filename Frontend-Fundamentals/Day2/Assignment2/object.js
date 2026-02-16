const user = {
    name: "abc",
    age: 20,
    city: "Pune"
};

console.log(Object.keys(user));
console.log(Object.values(user));
Object.entries(user).forEach(([key, value]) => {
    console.log(`${key}: ${value}`);
});
// Add new property
user.mobileNumber = "9876543210";

// Delete city property
delete user.city;

console.log("Updated Object:", user);

// Group users by role using modern Object.groupBy
const users = [
    { name: "Pratik", role: "admin" },
    { name: "Amit", role: "user" },
    { name: "Neha", role: "admin" },
    { name: "Ravi", role: "user" },
];

const groupedUsers = Object.groupBy(users, ({ role }) => role);

console.log("Grouped Users (Object.groupBy):", JSON.stringify(groupedUsers, null, 2));