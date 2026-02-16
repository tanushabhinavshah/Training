const x = [20, 4, 23, 56, 1, 23, 65, 78, 45, 3, 9, 6, 23, 1, 50];

const mul = x.map(num => num*2);
console.log(mul);

const filter = x.filter(num => num > 10);
console.log(filter);

const sum = x.reduce((acc, curr) => acc + curr, 0);
console.log(sum);

const rev = x.toReversed();
console.log(rev);