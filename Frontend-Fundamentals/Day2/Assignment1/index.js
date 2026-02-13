// Q1
function printName() {
    // if (true) {
    //     var name = "Akshay"; // var keyword is function scoped and not block scoped
    // this can cause leaking of variables
    // }
    // console.log(name);

    if (true) {
        let name = "Akshay"; // let or const use block scoping
    }
    console.log(name); // will give reference error 
}

// printName();


// Q2
// let age = "18";

// if (age === 18) { // will compare the data types too
//   console.log("Adult");
// } else {
//   console.log("Minor");
// }

let age = 18;   // change data type to number

if (age === 18) {
    console.log("Adult");
} else {
    console.log("Minor");
}


// Q3
// const arr = [10, 20, 30];
// for (let i = 0; i <= arr.length; i++) { // used <= value but arr[3] does not exist
//   console.log(arr[i]);
// }

const arr = [10, 20, 30];
for (let i = 0; i < arr.length; i++) { // changed to i < arr.length
    console.log(arr[i]);
}

// Q4
// let data;
// setTimeout(() => { // waits for 1s to run the code inside this block
//   data = "Loaded";
// }, 1000);
// console.log(data); // but this runs immediately, hence undefined output

let data;
setTimeout(() => {
    data = "Loaded";
    console.log(data); // shift the logic inside the block to get rid of undefined output
}, 1000);


// Q5
// function add(a, b) {
//   a + b; // return keyword missing
// }
// const result = add(2, 3); // no value is assigned to result
// console.log(result); // hence undefined output

function add(a, b) {
    return a + b; // added return keyword
}
// or
// const add = (a, b) => a + b; // arrow function has implicit return keyword
const result1 = add(2, 3);
console.log(result1);

// Q6
const user = {
    name: "John",
    age: 25,
};

// function updateAge(u) {
//     u.age = 30; // no error, but directly changes the value of the original object
        // not good practice, makes it harder to debug
// } 


function updateAge(u) {
    return { // create a new object and make changes in that object
        ...u,
        age: 30
    } // preserves the original object 
}

const updatedUser = updateAge(user);
console.log(user.age);
console.log(updatedUser.age);


// Q8
// fetch("https://jsonplaceholder.typicode.com/todos/1")
//   .then((res) => {
//     res.json(); // no return type 
//   })
//   .then((data) => {
// console.log(data);
//   });

fetch('https://jsonplaceholder.typicode.com/todos/1')
  .then(res => res.json()) // implicit return 
  .then((data) => {
    console.log(data);
});

// Q9
// const nums = [1, 2, 3, 4];
// const result = nums.map(No => { // wrong function used
//   if (n % 2 === 0) {
//     return n * 2;
//   }
// });
// console.log(result);

const nums = [1, 2, 3, 4];
const result = nums.filter(n => { // filters the even numbers
  if (n % 2 === 0) {
    return n * 2;
  }
});
console.log(result);

// Q10
// const person = {
//   name: "Amar",
//   greet: () => {
//     console.log("Hello " + this.name); // no context for this keyword here
//   },
// };
// person.greet();

const person = {
  name: "Amar",
  greet() {
    console.log("Hello " + this.name); // normal func declaration can use 'this' keyword
  },
};
person.greet();