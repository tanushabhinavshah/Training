let a = "19";
let b = 19;

console.log(a==b); // loose equality converts into compatible data types and compares
console.log(a===b); // strong equality checks the data type while comparing too, hence false

var c = "hello world";
console.log(c); // lower case
c = c.toLowerCase().split(' ').map(word => {
    return word.charAt(0).toUpperCase() + word.slice(1);
}).join(' ');
console.log(c); // title case