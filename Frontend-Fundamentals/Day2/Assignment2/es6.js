// object destructuring 
const user = {
    name: "Akshay",
    age: 25,
    city: "Pune"
};

const { name, age } = user;

console.log(name); 
console.log(age); 

// array merging using spread 
const arr1 = [1, 2, 3];
const arr2 = [4, 5, 6];

const mergedArray = [...arr1, ...arr2];

console.log(mergedArray);


// func to accept 5 nums and print their sum
function sumAll(...numbers) {
    return numbers.reduce((acc, curr) => acc + curr, 0);
}

const result = sumAll(10, 20, 30, 40, 50);
console.log("Sum of all numbers:", result);