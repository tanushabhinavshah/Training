function createCounter() {
    let count = 0; 

    return function() {
        count++; 
        return count;
    };
}

const counter = createCounter();

console.log(counter()); 
console.log(counter()); 
console.log(counter()); 

const newCount = createCounter();
console.log(newCount()); 

// inner functions access outer variables due to the scope in which they are defined
// inner funcs can access variables of their, their parent and so on.